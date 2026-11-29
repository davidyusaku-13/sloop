package io.github.davidyusaku13.sloop.camera

import android.media.MediaCodec
import android.media.MediaCodecInfo
import android.media.MediaFormat
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import android.util.Size
import android.view.Surface

/**
 * The phone's hardware H.264 encoder, set up for low delay: baseline
 * profile (no B-frames), constant bitrate, a key frame every second, and
 * Android 11's low-latency mode where the encoder supports it.
 */
class VideoEncoder(
    val size: Size,
    private val fps: Int,
    private val bitrate: Int,
    private val hub: FrameHub,
    private val onError: (String) -> Unit,
) {
    private val thread = HandlerThread("encoder").apply { start() }
    private val codec = MediaCodec.createEncoderByType(MediaFormat.MIMETYPE_VIDEO_AVC)
    lateinit var inputSurface: Surface
        private set

    @Volatile private var sps: ByteArray? = null
    @Volatile private var pps: ByteArray? = null

    /** What the encoder agreed to, for the status screen. */
    var lowLatency = false
        private set

    fun start() {
        val caps = codec.codecInfo.getCapabilitiesForType(MediaFormat.MIMETYPE_VIDEO_AVC)
        val format = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, size.width, size.height).apply {
            setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface)
            setInteger(MediaFormat.KEY_BIT_RATE, bitrate)
            setInteger(MediaFormat.KEY_FRAME_RATE, fps)
            setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 1)
            setInteger(MediaFormat.KEY_PROFILE, MediaCodecInfo.CodecProfileLevel.AVCProfileBaseline)
            setInteger(MediaFormat.KEY_LEVEL, MediaCodecInfo.CodecProfileLevel.AVCLevel31)
            setInteger(MediaFormat.KEY_PRIORITY, 0) // real time
            if (caps.encoderCapabilities.isBitrateModeSupported(MediaCodecInfo.EncoderCapabilities.BITRATE_MODE_CBR)) {
                setInteger(MediaFormat.KEY_BITRATE_MODE, MediaCodecInfo.EncoderCapabilities.BITRATE_MODE_CBR)
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                setInteger(MediaFormat.KEY_MAX_B_FRAMES, 0)
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R &&
                caps.isFeatureSupported(MediaCodecInfo.CodecCapabilities.FEATURE_LowLatency)
            ) {
                setInteger(MediaFormat.KEY_LOW_LATENCY, 1)
                lowLatency = true
            }
        }
        codec.setCallback(callback, Handler(thread.looper))
        codec.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE)
        inputSurface = codec.createInputSurface()
        codec.start()
        Log.i(TAG, "encoder ${codec.name} ${size.width}x${size.height} $fps fps ${bitrate / 1000} kbit/s low latency=$lowLatency")
    }

    fun requestKeyFrame() {
        try {
            codec.setParameters(Bundle().apply { putInt(MediaCodec.PARAMETER_KEY_REQUEST_SYNC_FRAME, 0) })
        } catch (e: IllegalStateException) {
            // stopping
        }
    }

    /** Changes the bitrate without restarting the encoder. */
    fun setBitrate(bps: Int) {
        try {
            codec.setParameters(Bundle().apply { putInt(MediaCodec.PARAMETER_KEY_VIDEO_BITRATE, bps) })
        } catch (e: IllegalStateException) {
        }
    }

    fun stop() {
        try {
            codec.stop()
        } catch (e: IllegalStateException) {
        }
        codec.release()
        inputSurface.release()
        thread.quitSafely()
    }

    private fun setConfig(nals: List<ByteArray>) {
        for (n in nals) when (H264.type(n)) {
            H264.NAL_SPS -> sps = n
            H264.NAL_PPS -> pps = n
        }
        val s = sps
        val p = pps
        if (s != null && p != null) hub.setConfig(s, p)
    }

    private val callback = object : MediaCodec.Callback() {
        override fun onInputBufferAvailable(codec: MediaCodec, index: Int) {
            // Input comes from the surface.
        }

        override fun onOutputBufferAvailable(codec: MediaCodec, index: Int, info: MediaCodec.BufferInfo) {
            val buf = codec.getOutputBuffer(index)
            val bytes = ByteArray(info.size)
            if (buf != null) {
                buf.position(info.offset)
                buf.get(bytes, 0, info.size)
            }
            codec.releaseOutputBuffer(index, false)
            if (bytes.isEmpty()) return

            val nals = H264.splitNals(bytes)
            if (info.flags and MediaCodec.BUFFER_FLAG_CODEC_CONFIG != 0) {
                setConfig(nals)
                return
            }
            val key = info.flags and MediaCodec.BUFFER_FLAG_KEY_FRAME != 0 || nals.any { H264.type(it) == H264.NAL_IDR }
            // Put SPS and PPS in front of every key frame, so a viewer can
            // start at any of them.
            val s = sps
            val p = pps
            val withConfig = if (key && s != null && p != null && nals.none { H264.type(it) == H264.NAL_SPS }) {
                listOf(s, p) + nals
            } else {
                nals
            }
            hub.publish(Frame(withConfig, info.presentationTimeUs, key))
        }

        override fun onError(codec: MediaCodec, e: MediaCodec.CodecException) {
            Log.e(TAG, "encoder error", e)
            onError("Encoder error ${e.diagnosticInfo}")
        }

        override fun onOutputFormatChanged(codec: MediaCodec, format: MediaFormat) {
            val csd = listOfNotNull(format.getByteBuffer("csd-0"), format.getByteBuffer("csd-1")).flatMap {
                val b = ByteArray(it.remaining())
                it.get(b)
                H264.splitNals(b)
            }
            setConfig(csd)
        }
    }

    companion object {
        private const val TAG = "SloopEncoder"
    }
}
