package io.github.davidyusaku13.sloop.camera

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.io.DataInputStream
import java.net.Socket

class RtspServerTest {
    private val hub = FrameHub()
    private lateinit var server: RtspServer
    private lateinit var sock: Socket
    private lateinit var input: DataInputStream
    private var cseq = 0

    private val sps = byteArrayOf(0x67, 0x42, 0xC0.toByte(), 0x1F, 1)
    private val pps = byteArrayOf(0x68, 2)

    @Before
    fun setUp() {
        hub.setConfig(sps, pps)
        server = RtspServer(0, hub)
        server.start()
        sock = Socket("127.0.0.1", server.localPort)
        sock.soTimeout = 5000
        input = DataInputStream(sock.getInputStream())
    }

    @After
    fun tearDown() {
        sock.close()
        server.stop()
    }

    private fun request(method: String, url: String, vararg headers: String): Pair<String, String> {
        cseq++
        val req = "$method $url RTSP/1.0\r\nCSeq: $cseq\r\n" + headers.joinToString("") { "$it\r\n" } + "\r\n"
        sock.getOutputStream().write(req.toByteArray())
        val head = StringBuilder()
        while (!head.endsWith("\r\n\r\n")) head.append(input.read().toChar())
        val len = Regex("Content-Length: (\\d+)").find(head)?.groupValues?.get(1)?.toInt() ?: 0
        val body = ByteArray(len).also { input.readFully(it) }
        assertTrue(head.toString(), head.contains("CSeq: $cseq\r\n"))
        return head.toString() to String(body)
    }

    @Test
    fun playsOverTcpStartingAtAKeyFrame() {
        val url = "rtsp://127.0.0.1:${server.localPort}/camera"
        assertTrue(request("OPTIONS", url).first.startsWith("RTSP/1.0 200"))

        val (head, sdp) = request("DESCRIBE", url, "Accept: application/sdp")
        assertTrue(head.contains("Content-Base: $url/"))
        assertTrue(sdp, sdp.contains("profile-level-id=42c01f"))
        assertTrue(sdp, sdp.contains("sprop-parameter-sets=Z0LAHwE=,aAI="))

        val setup = request("SETUP", "$url/trackID=0", "Transport: RTP/AVP/TCP;unicast;interleaved=0-1").first
        assertTrue(setup, setup.contains("Transport: RTP/AVP/TCP;unicast;interleaved=0-1"))
        val session = Regex("Session: ([0-9a-f]+)").find(setup)!!.groupValues[1]

        var keyRequested = false
        hub.onKeyFrameNeeded = { keyRequested = true }
        assertTrue(request("PLAY", url, "Session: $session").first.startsWith("RTSP/1.0 200"))
        assertTrue("PLAY asks the encoder for a key frame", keyRequested)

        // A frame before the first key frame is skipped.
        Thread.sleep(100)
        hub.publish(Frame(listOf(byteArrayOf(0x41, 9)), 0, key = false))
        hub.publish(Frame(listOf(sps, pps, byteArrayOf(0x65, 7, 7)), 33_000, key = true))

        val types = (1..3).map {
            assertEquals('$'.code, input.read())
            assertEquals(0, input.read())
            val len = input.readUnsignedShort()
            val pkt = ByteArray(len).also { input.readFully(it) }
            pkt[12].toInt() and 0x1F
        }
        assertEquals(listOf(H264.NAL_SPS, H264.NAL_PPS, H264.NAL_IDR), types)
    }

    @Test
    fun refusesSetupWithoutATransport() {
        val head = request("SETUP", "rtsp://127.0.0.1/camera/trackID=0", "Transport: RTP/AVP/XYZ").first
        assertTrue(head, head.startsWith("RTSP/1.0 461"))
    }
}
