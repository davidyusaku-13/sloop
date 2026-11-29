package io.github.davidyusaku13.sloop.camera

import android.annotation.SuppressLint
import android.content.Context
import android.hardware.camera2.CameraCaptureSession
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraDevice
import android.hardware.camera2.CameraManager
import android.hardware.camera2.CaptureRequest
import android.media.MediaCodec
import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import android.util.Range
import android.util.Size
import android.view.Surface

/** Feeds the back camera into a surface, normally the encoder's. */
class CameraSource(
    context: Context,
    private val surface: Surface,
    private val fps: Int,
    private val onError: (String) -> Unit,
) {
    private val manager = context.getSystemService(CameraManager::class.java)
    private val thread = HandlerThread("camera").apply { start() }
    private val handler = Handler(thread.looper)
    private val cameraId = backCamera(manager)
    private var device: CameraDevice? = null
    private var session: CameraCaptureSession? = null

    @SuppressLint("MissingPermission") // the service checks before starting
    fun open() {
        manager.openCamera(cameraId, object : CameraDevice.StateCallback() {
            override fun onOpened(camera: CameraDevice) {
                device = camera
                startSession(camera)
            }

            override fun onDisconnected(camera: CameraDevice) {
                camera.close()
                device = null
                onError("Another app took the camera")
            }

            override fun onError(camera: CameraDevice, error: Int) {
                camera.close()
                device = null
                onError("Camera error $error")
            }
        }, handler)
    }

    @Suppress("DEPRECATION") // the replacement needs Android 9
    private fun startSession(camera: CameraDevice) {
        camera.createCaptureSession(listOf(surface), object : CameraCaptureSession.StateCallback() {
            override fun onConfigured(s: CameraCaptureSession) {
                session = s
                val request = camera.createCaptureRequest(CameraDevice.TEMPLATE_RECORD).apply {
                    addTarget(surface)
                    fpsRange()?.let { set(CaptureRequest.CONTROL_AE_TARGET_FPS_RANGE, it) }
                    set(CaptureRequest.CONTROL_AF_MODE, CaptureRequest.CONTROL_AF_MODE_CONTINUOUS_VIDEO)
                }.build()
                s.setRepeatingRequest(request, null, handler)
            }

            override fun onConfigureFailed(s: CameraCaptureSession) {
                onError("The camera refused this video size")
            }
        }, handler)
    }

    /** A fixed frame rate if the camera has one, so frames come evenly. */
    private fun fpsRange(): Range<Int>? {
        val ranges = manager.getCameraCharacteristics(cameraId)
            .get(CameraCharacteristics.CONTROL_AE_AVAILABLE_TARGET_FPS_RANGES) ?: return null
        return ranges.firstOrNull { it.lower == fps && it.upper == fps }
            ?: ranges.filter { it.upper == fps }.maxByOrNull { it.lower }
    }

    fun close() {
        try {
            session?.close()
            device?.close()
        } catch (e: Exception) {
            Log.w(TAG, "closing camera", e)
        }
        session = null
        device = null
        thread.quitSafely()
    }

    companion object {
        private const val TAG = "SloopCamera"

        private fun backCamera(m: CameraManager): String =
            m.cameraIdList.firstOrNull {
                m.getCameraCharacteristics(it).get(CameraCharacteristics.LENS_FACING) == CameraCharacteristics.LENS_FACING_BACK
            } ?: m.cameraIdList.first()

        /** The largest 16:9 size up to [maxWidth] that the camera can send to an encoder. */
        fun pickSize(context: Context, maxWidth: Int): Size {
            val m = context.getSystemService(CameraManager::class.java)
            val map = m.getCameraCharacteristics(backCamera(m))
                .get(CameraCharacteristics.SCALER_STREAM_CONFIGURATION_MAP)
            val sizes = map?.getOutputSizes(MediaCodec::class.java).orEmpty()
            return sizes.filter { it.width <= maxWidth && it.width * 9 == it.height * 16 }.maxByOrNull { it.width }
                ?: sizes.filter { it.width <= maxWidth }.maxByOrNull { it.width * it.height }
                ?: Size(1280, 720)
        }
    }
}
