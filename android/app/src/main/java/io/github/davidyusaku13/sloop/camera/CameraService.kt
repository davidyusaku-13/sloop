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
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.IBinder
import android.os.PowerManager
import android.util.Log
import java.net.Inet4Address
import java.net.NetworkInterface

/**
 * Runs the camera, the encoder and the RTSP server in the foreground, so
 * streaming continues with the screen off.
 */
class CameraService : Service() {
    private var encoder: VideoEncoder? = null
    private var camera: CameraSource? = null
    private var server: RtspServer? = null
    private var wakeLock: PowerManager.WakeLock? = null
    private var wifiLock: WifiManager.WifiLock? = null
    private var nsdListener: NsdManager.RegistrationListener? = null

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stopSelf()
            return START_NOT_STICKY
        }
        if (server != null) return START_NOT_STICKY

        val url = "rtsp://${wifiAddress() ?: "phone-ip"}:$PORT$PATH"
        goForeground(url)
        if (checkSelfPermission(Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED) {
            fail("Camera permission is off")
            return START_NOT_STICKY
        }
        try {
            start(url)
        } catch (e: Exception) {
            Log.e(TAG, "start failed", e)
            fail(e.message ?: e.toString())
        }
        // Not sticky: Android doesn't let a service restarted in the
        // background open the camera, so a restart would only fail.
        return START_NOT_STICKY
    }

    private fun start(url: String) {
        val hub = FrameHub()
        val size = CameraSource.pickSize(this, MAX_WIDTH)
        val enc = VideoEncoder(size, FPS, BITRATE, hub).also { it.start() }
        encoder = enc
        hub.onKeyFrameNeeded = enc::requestKeyFrame
        camera = CameraSource(this, enc.inputSurface, FPS) { msg -> fail(msg) }.also { it.open() }
        server = RtspServer(PORT, hub, log = { Log.i(TAG, it) }, onViewers = { n ->
            Status.update { it.copy(viewers = n) }
        }).also { it.start() }

        wakeLock = getSystemService(PowerManager::class.java)
            .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "sloop:camera").apply { acquire() }
        val wifiMode = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            WifiManager.WIFI_MODE_FULL_LOW_LATENCY
        } else {
            @Suppress("DEPRECATION") WifiManager.WIFI_MODE_FULL_HIGH_PERF
        }
        wifiLock = getSystemService(WifiManager::class.java)
            .createWifiLock(wifiMode, "sloop:camera").apply { acquire() }
        advertise()

        val detail = "${size.width}x${size.height}, $FPS fps, ${BITRATE / 1_000_000} Mbit/s" +
            if (enc.lowLatency) ", low-latency encoder" else ""
        Status.update { Status.State(running = true, url = url, detail = detail) }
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

    private fun fail(message: String) {
        Status.update { it.copy(running = false, error = message) }
        stopSelf()
    }

    override fun onDestroy() {
        nsdListener?.let {
            try {
                getSystemService(NsdManager::class.java).unregisterService(it)
            } catch (e: IllegalArgumentException) {
            }
        }
        server?.stop()
        camera?.close()
        encoder?.stop()
        wakeLock?.release()
        wifiLock?.release()
        server = null
        Status.update { it.copy(running = false, viewers = 0) }
        super.onDestroy()
    }

    private fun goForeground(url: String) {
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
            .addAction(Notification.Action.Builder(null, getString(R.string.stop), stop).build())
            .build()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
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
