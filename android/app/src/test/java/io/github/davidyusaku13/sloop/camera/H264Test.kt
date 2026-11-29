package io.github.davidyusaku13.sloop.camera

import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class H264Test {
    private fun bytes(vararg v: Int) = ByteArray(v.size) { v[it].toByte() }

    @Test
    fun splitsThreeAndFourByteStartCodes() {
        val stream = bytes(0, 0, 0, 1, 0x67, 1, 2, 0, 0, 1, 0x68, 3, 0, 0, 0, 1, 0x65, 4, 5)
        val nals = H264.splitNals(stream)
        assertEquals(3, nals.size)
        assertArrayEquals(bytes(0x67, 1, 2), nals[0])
        assertArrayEquals(bytes(0x68, 3), nals[1])
        assertArrayEquals(bytes(0x65, 4, 5), nals[2])
        assertEquals(H264.NAL_SPS, H264.type(nals[0]))
        assertEquals(H264.NAL_IDR, H264.type(nals[2]))
    }

    @Test
    fun smallNalsGoInOnePacketEach() {
        val p = RtpPacketizer(ssrc = 7, maxPacket = 100)
        val packets = p.packetize(Frame(listOf(bytes(0x67, 1), bytes(0x65, 2, 3)), ptsUs = 1_000_000, key = true))
        assertEquals(2, packets.size)
        assertEquals(0x80, packets[0][0].toInt() and 0xFF)
        assertEquals("marker only on the last packet", 96, packets[0][1].toInt() and 0xFF)
        assertEquals(0x80 or 96, packets[1][1].toInt() and 0xFF)
        assertArrayEquals(bytes(0x65, 2, 3), packets[1].copyOfRange(12, packets[1].size))
        val seq0 = ((packets[0][2].toInt() and 0xFF) shl 8) or (packets[0][3].toInt() and 0xFF)
        val seq1 = ((packets[1][2].toInt() and 0xFF) shl 8) or (packets[1][3].toInt() and 0xFF)
        assertEquals((seq0 + 1) and 0xFFFF, seq1)
    }

    @Test
    fun largeNalIsSplitIntoFuA() {
        val nal = ByteArray(250) { if (it == 0) 0x65.toByte() else it.toByte() }
        val packets = RtpPacketizer(ssrc = 1, maxPacket = 100).packetize(Frame(listOf(nal), 0, true))
        assertTrue(packets.size > 1)
        val rebuilt = ArrayList<Byte>()
        packets.forEachIndexed { i, pkt ->
            assertTrue(pkt.size <= 100)
            assertEquals("FU-A indicator", (0x65 and 0xE0) or 28, pkt[12].toInt() and 0xFF)
            val fu = pkt[13].toInt() and 0xFF
            assertEquals(i == 0, fu and 0x80 != 0)
            assertEquals(i == packets.size - 1, fu and 0x40 != 0)
            assertEquals(5, fu and 0x1F)
            assertEquals(i == packets.size - 1, pkt[1].toInt() and 0x80 != 0)
            for (b in pkt.copyOfRange(14, pkt.size)) rebuilt.add(b)
        }
        assertArrayEquals(nal.copyOfRange(1, nal.size), rebuilt.toByteArray())
    }
}
