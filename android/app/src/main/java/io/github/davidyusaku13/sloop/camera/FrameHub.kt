package io.github.davidyusaku13.sloop.camera

import java.util.concurrent.CopyOnWriteArrayList

/** Hands encoded frames from the encoder to every viewer. */
class FrameHub {
    private val lock = Object()
    private var sps: ByteArray? = null
    private var pps: ByteArray? = null
    private val sinks = CopyOnWriteArrayList<(Frame) -> Unit>()

    /** Asks the encoder for a key frame so a new viewer can start right away. */
    @Volatile
    var onKeyFrameNeeded: () -> Unit = {}

    fun setConfig(sps: ByteArray, pps: ByteArray) = synchronized(lock) {
        this.sps = sps
        this.pps = pps
        lock.notifyAll()
    }

    /** Waits until the encoder has produced its SPS and PPS. */
    fun awaitConfig(timeoutMs: Long): Pair<ByteArray, ByteArray>? = synchronized(lock) {
        val deadline = System.currentTimeMillis() + timeoutMs
        while (sps == null || pps == null) {
            val left = deadline - System.currentTimeMillis()
            if (left <= 0) return null
            lock.wait(left)
        }
        sps!! to pps!!
    }

    fun publish(frame: Frame) {
        for (s in sinks) s(frame)
    }

    fun add(sink: (Frame) -> Unit) = sinks.add(sink)
    fun remove(sink: (Frame) -> Unit) = sinks.remove(sink)
}
