package io.github.davidyusaku13.sloop.camera

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.PackageManager
import android.content.pm.ServiceInfo
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.os.PowerManager
import android.os.SystemClock
import android.util.Log
import java.net.Inet4Address
import java.net.NetworkInterface

/**
 * Runs the camera, the encoder and the RTSP server in the foreground, so
 * streaming continues with the screen off.
 *
 * The RTSP server lives as long as the service. The camera and encoder (the
 * pipeline) are restarted whenever they fail or stop sending frames, with a
 * growing wait between tries, so viewers stay connected and get the picture
 * back on their own.
 */
class CameraService : Service() {
    private val main = Handler(Looper.getMainLooper())
    private val hub = FrameHub()
    private var server: RtspServer? = null
    private var encoder: VideoEncoder? = null
    private var camera: CameraSource? = null
    private var wakeLock: PowerManager.WakeLock? = null
    private var wifiLock: WifiManager.WifiLock? = null
    private var nsdListener: NsdManager.RegistrationListener? = null
    private var networkCallback: ConnectivityManager.NetworkCallback? = null
    private var thermalListener: PowerManager.OnThermalStatusChangedListener? = null

    private var url = ""
    private var detail = ""
    private var startedAt = 0L
    private var pipelineStartedAt = 0L
    private var restarts = 0
    private var backoffMs = FIRST_RETRY_MS
    private var hot = false
    private var stopping = false

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stopSelf()
            return START_NOT_STICKY
        }
        if (server != null) return START_NOT_STICKY

        url = urlFor(wifiAddress())
        goForeground()
        if (checkSelfPermission(Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED) {
            fail("Camera permission is off")
            return START_NOT_STICKY
        }
        try {
            server = RtspServer(PORT, hub, log = { Log.i(TAG, it) }, onViewers = { n ->
                Status.update { it.copy(viewers = n) }
            }).also { it.start() }
        } catch (e: Exception) {
            Log.e(TAG, "RTSP server failed", e)
            fail("Port $PORT is in use: ${e.message}")
            return START_NOT_STICKY
        }
        acquireLocks()
        advertise()
        watchNetwork()
        watchHeat()
        startedAt = SystemClock.elapsedRealtime()
        startPipeline()
        main.postDelayed(watchdog, WATCHDOG_MS)
        // Not sticky: Android doesn't let a service restarted in the
        // background open the camera, so a restart would only fail.
        return START_NOT_STICKY
    }

    // --- the camera and encoder -------------------------------------------

    private fun startPipeline() {
        if (stopping) return
        try {
            val size = CameraSource.pickSize(this, MAX_WIDTH)
            val gen = generation
            val fault: (String) -> Unit = { msg -> main.post { if (gen == generation) retry(msg) } }
            val enc = VideoEncoder(size, FPS, bitrate(), hub, onError = fault)
            enc.start()
            encoder = enc
            hub.onKeyFrameNeeded = enc::requestKeyFrame
            camera = CameraSource(this, enc.inputSurface, FPS, fault).also { it.open() }
            pipelineStartedAt = SystemClock.elapsedRealtime()
            hub.resetFrameClock()
            detail = "${size.width}x${size.height}, $FPS fps, ${bitrate() / 1_000_000.0} Mbit/s" +
                if (enc.lowLatency) ", low-latency encoder" else ""
            publish(problem = null)
        } catch (e: Exception) {
            Log.e(TAG, "pipeline start failed", e)
            retry(e.message ?: e.toString())
        }
    }

    private fun stopPipeline() {
        generation++
        hub.onKeyFrameNeeded = {}
        camera?.close()
        camera = null
        encoder?.stop()
        encoder = null
    }

    private var retryPending = false

    // Bumped each time the pipeline stops, so a late error from a camera or
    // encoder that's already closed can't restart the new one.
    private var generation = 0

    /** Stops the pipeline and starts it again after a growing wait. */
    private fun retry(reason: String) {
        if (stopping || retryPending) return
        Log.w(TAG, "restarting the camera in ${backoffMs / 1000} s: $reason")
        stopPipeline()
        restarts++
        retryPending = true
        publish(problem = "$reason. Trying again in ${backoffMs / 1000} s.")
        main.postDelayed({
            retryPending = false
            startPipeline()
        }, backoffMs)
        backoffMs = (backoffMs * 2).coerceAtMost(MAX_RETRY_MS)
    }

    /** Restarts the pipeline when frames stop, and resets the wait once it's healthy. */
    private val watchdog = object : Runnable {
        override fun run() {
            if (stopping) return
            val now = SystemClock.elapsedRealtime()
            if (encoder != null && !retryPending) {
                val sinceFrame = now - hub.lastFrameAt.coerceAtLeast(pipelineStartedAt)
                if (sinceFrame > STALL_MS) {
                    retry("No frames from the camera for ${sinceFrame / 1000} s")
                } else if (now - pipelineStartedAt > HEALTHY_MS) {
                    backoffMs = FIRST_RETRY_MS
                }
            }
            publish(problem = Status.state.problem)
            main.postDelayed(this, WATCHDOG_MS)
        }
    }

    private fun bitrate() = if (hot) BITRATE / 2 else BITRATE

    // --- the phone around it ------------------------------------------------

    private fun acquireLocks() {
        wakeLock = getSystemService(PowerManager::class.java)
            .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "sloop:camera").apply { acquire() }
        val wifiMode = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            WifiManager.WIFI_MODE_FULL_LOW_LATENCY
        } else {
            @Suppress("DEPRECATION") WifiManager.WIFI_MODE_FULL_HIGH_PERF
        }
        wifiLock = getSystemService(WifiManager::class.java)
            .createWifiLock(wifiMode, "sloop:camera").apply { acquire() }
    }

    /** Lets `sloop discover` and other apps find the phone by name. */
    private fun advertise() {
        val info = NsdServiceInfo().apply {
            serviceName = "Sloop Camera (${Build.MODEL})"
            serviceType = "_rtsp._tcp"
            port = PORT
            setAttribute("path", PATH)
        }
        val listener = object : NsdManager.RegistrationListener {
            override fun onServiceRegistered(info: NsdServiceInfo) {}
            override fun onRegistrationFailed(info: NsdServiceInfo, code: Int) {
                Log.w(TAG, "mDNS registration failed: $code")
            }
            override fun onServiceUnregistered(info: NsdServiceInfo) {}
            override fun onUnregistrationFailed(info: NsdServiceInfo, code: Int) {}
        }
        getSystemService(NsdManager::class.java).registerService(info, NsdManager.PROTOCOL_DNS_SD, listener)
        nsdListener = listener
    }

    /** Keeps the address on screen right when the phone joins another network or gets a new IP. */
    private fun watchNetwork() {
        val cb = object : ConnectivityManager.NetworkCallback() {
            override fun onLinkPropertiesChanged(network: Network, lp: LinkProperties) = main.post { refreshUrl() }.let {}
            override fun onLost(network: Network) = main.post { refreshUrl() }.let {}
        }
        getSystemService(ConnectivityManager::class.java).registerDefaultNetworkCallback(cb)
        networkCallback = cb
    }

    private fun refreshUrl() {
        val fresh = urlFor(wifiAddress())
        if (fresh == url) return
        Log.i(TAG, "address changed to $fresh")
        url = fresh
        goForeground()
        publish(problem = Status.state.problem)
    }

    /** Halves the bitrate while the phone is too hot, so it can cool down. */
    private fun watchHeat() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) return
        val l = PowerManager.OnThermalStatusChangedListener { status ->
            val nowHot = status >= PowerManager.THERMAL_STATUS_SEVERE
            if (nowHot == hot) return@OnThermalStatusChangedListener
            hot = nowHot
            Log.w(TAG, "thermal status $status; bitrate now ${bitrate()}")
            encoder?.setBitrate(bitrate())
            detail = detail.replace(Regex("[0-9.]+ Mbit/s"), "${bitrate() / 1_000_000.0} Mbit/s")
            publish(problem = Status.state.problem)
        }
        getSystemService(PowerManager::class.java).addThermalStatusListener(main::post, l)
        thermalListener = l
    }

    // --- status ----------------------------------------------------------------

    private fun publish(problem: String?) {
        val up = (SystemClock.elapsedRealtime() - startedAt) / 1000
        val health = buildString {
            append("Up ").append(duration(up))
            if (restarts > 0) append(", camera restarted ").append(restarts).append(if (restarts == 1) " time" else " times")
            if (hot) append(". The phone is hot, so the bitrate is halved")
        }
        Status.update {
            it.copy(running = true, url = url, detail = detail, health = health, problem = problem, error = null)
        }
    }

    private fun fail(message: String) {
        Status.update { it.copy(running = false, error = message, problem = null) }
        stopSelf()
    }

    override fun onDestroy() {
        stopping = true
        main.removeCallbacksAndMessages(null)
        nsdListener?.let {
            try {
                getSystemService(NsdManager::class.java).unregisterService(it)
            } catch (e: IllegalArgumentException) {
            }
        }
        networkCallback?.let { getSystemService(ConnectivityManager::class.java).unregisterNetworkCallback(it) }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            thermalListener?.let { getSystemService(PowerManager::class.java).removeThermalStatusListener(it) }
        }
        server?.stop()
        server = null
        stopPipeline()
        wakeLock?.release()
        wifiLock?.release()
        Status.update { it.copy(running = false, viewers = 0, problem = null) }
        super.onDestroy()
    }

    private fun goForeground() {
        val nm = getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(
            NotificationChannel(CHANNEL, getString(R.string.channel_name), NotificationManager.IMPORTANCE_LOW)
        )
        val open = PendingIntent.getActivity(
            this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE
        )
        val stop = PendingIntent.getService(
            this, 1, Intent(this, CameraService::class.java).setAction(ACTION_STOP), PendingIntent.FLAG_IMMUTABLE
        )
        val n = Notification.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle(getString(R.string.streaming))
            .setContentText(url)
            .setContentIntent(open)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .addAction(Notification.Action.Builder(null, getString(R.string.stop), stop).build())
            .build()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            startForeground(NOTIFICATION_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_CAMERA)
        } else {
            startForeground(NOTIFICATION_ID, n)
        }
    }

    companion object {
        private const val TAG = "SloopService"
        const val ACTION_STOP = "io.github.davidyusaku13.sloop.camera.STOP"
        const val PORT = 8554
        const val PATH = "/camera"
        private const val CHANNEL = "streaming"
        private const val NOTIFICATION_ID = 1

        const val MAX_WIDTH = 1280
        const val FPS = 30
        const val BITRATE = 4_000_000

        private const val FIRST_RETRY_MS = 2_000L
        private const val MAX_RETRY_MS = 30_000L
        private const val WATCHDOG_MS = 5_000L
        private const val STALL_MS = 10_000L
        private const val HEALTHY_MS = 60_000L

        private fun urlFor(ip: String?) = "rtsp://${ip ?: "no-network"}:$PORT$PATH"

        fun duration(seconds: Long): String = when {
            seconds < 60 -> "${seconds}s"
            seconds < 3600 -> "${seconds / 60}m"
            else -> "${seconds / 3600}h ${seconds % 3600 / 60}m"
        }

        /** The phone's IPv4 address on Wi-Fi, or on any local network. */
        fun wifiAddress(): String? {
            val candidates = NetworkInterface.getNetworkInterfaces()?.toList().orEmpty()
                .filter { it.isUp && !it.isLoopback }
                .sortedByDescending { it.name.startsWith("wlan") }
            for (nif in candidates) {
                val a = nif.inetAddresses.toList().firstOrNull { it is Inet4Address && it.isSiteLocalAddress }
                if (a != null) return a.hostAddress
            }
            return null
        }
    }
}
