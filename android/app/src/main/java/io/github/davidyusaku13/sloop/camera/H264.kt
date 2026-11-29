package io.github.davidyusaku13.sloop.camera

/** One encoded picture: its NAL units without start codes. */
class Frame(val nals: List<ByteArray>, val ptsUs: Long, val key: Boolean)

object H264 {
    const val NAL_IDR = 5
    const val NAL_SPS = 7
    const val NAL_PPS = 8

    fun type(nal: ByteArray): Int = nal[0].toInt() and 0x1F

    /** Splits an Annex B byte stream (00 00 01 or 00 00 00 01 start codes) into NAL units. */
    fun splitNals(buf: ByteArray): List<ByteArray> {
        val nals = ArrayList<ByteArray>(4)
        var start = -1
        var i = 0
        while (i + 2 < buf.size) {
            if (buf[i].toInt() == 0 && buf[i + 1].toInt() == 0 && buf[i + 2].toInt() == 1) {
                if (start >= 0) nals.add(trimmed(buf, start, i))
                i += 3
                start = i
            } else {
                i++
            }
        }
        if (start >= 0 && start < buf.size) nals.add(trimmed(buf, start, buf.size))
        else if (start < 0 && buf.isNotEmpty()) nals.add(buf.copyOf())
        return nals.filter { it.isNotEmpty() }
    }

    // A 4-byte start code leaves a zero at the end of the previous NAL; drop it.
    private fun trimmed(buf: ByteArray, from: Int, to: Int): ByteArray {
        var end = to
        while (end > from && buf[end - 1].toInt() == 0) end--
        return buf.copyOfRange(from, end)
    }
}

/**
 * Packs frames into RTP packets (RFC 6184, packetization mode 1). Each viewer
 * has its own packetizer so its sequence numbers have no gaps, even when it
 * skips frames.
 */
class RtpPacketizer(
    private val ssrc: Int,
    private val payloadType: Int = 96,
    private val maxPacket: Int = 1400,
) {
    private var seq = (Math.random() * 0xFFFF).toInt()
    private val tsOffset = (Math.random() * Int.MAX_VALUE).toLong()

    fun packetize(frame: Frame): List<ByteArray> {
        val ts = (frame.ptsUs * 9 / 100 + tsOffset) and 0xFFFFFFFFL
        val out = ArrayList<ByteArray>()
        val maxPayload = maxPacket - HEADER
        frame.nals.forEachIndexed { n, nal ->
            val lastNal = n == frame.nals.size - 1
            if (nal.size <= maxPayload) {
                out.add(packet(ts, lastNal, nal, 0, nal.size, null))
                return@forEachIndexed
            }
            // FU-A: the NAL header is split into an indicator and a header,
            // and the rest is sent in pieces.
            val indicator = (nal[0].toInt() and 0xE0) or 28
            val type = nal[0].toInt() and 0x1F
            var pos = 1
            val chunk = maxPayload - 2
            while (pos < nal.size) {
                val len = minOf(chunk, nal.size - pos)
                val first = pos == 1
                val last = pos + len == nal.size
                val fuHeader = type or (if (first) 0x80 else 0) or (if (last) 0x40 else 0)
                out.add(packet(ts, lastNal && last, nal, pos, len, byteArrayOf(indicator.toByte(), fuHeader.toByte())))
                pos += len
            }
        }
        return out
    }

    private fun packet(ts: Long, marker: Boolean, src: ByteArray, off: Int, len: Int, prefix: ByteArray?): ByteArray {
        val p = ByteArray(HEADER + (prefix?.size ?: 0) + len)
        p[0] = 0x80.toByte()
        p[1] = ((if (marker) 0x80 else 0) or payloadType).toByte()
        p[2] = (seq shr 8).toByte()
        p[3] = seq.toByte()
        p[4] = (ts shr 24).toByte()
        p[5] = (ts shr 16).toByte()
        p[6] = (ts shr 8).toByte()
        p[7] = ts.toByte()
        p[8] = (ssrc shr 24).toByte()
        p[9] = (ssrc shr 16).toByte()
        p[10] = (ssrc shr 8).toByte()
        p[11] = ssrc.toByte()
        var at = HEADER
        if (prefix != null) {
            prefix.copyInto(p, at)
            at += prefix.size
        }
        src.copyInto(p, at, off, off + len)
        seq = (seq + 1) and 0xFFFF
        return p
    }

    companion object {
        const val HEADER = 12
    }
}
