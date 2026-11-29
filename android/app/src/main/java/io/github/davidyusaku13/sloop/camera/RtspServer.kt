package io.github.davidyusaku13.sloop.camera

import java.io.BufferedInputStream
import java.io.BufferedOutputStream
import java.io.IOException
import java.io.InputStream
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.SocketException
import java.util.Base64
import java.util.concurrent.ArrayBlockingQueue
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.TimeUnit
import kotlin.random.Random

/**
 * A small RTSP server for one H.264 stream. It speaks just enough RTSP for
 * ffmpeg, VLC and NVRs: OPTIONS, DESCRIBE, SETUP (TCP or UDP), PLAY,
 * GET_PARAMETER and TEARDOWN.
 *
 * It never queues more than [QUEUE_FRAMES] frames for a viewer. A viewer
 * that falls behind skips to the next key frame instead of getting further
 * and further behind.
 */
class RtspServer(
    private val port: Int,
    private val hub: FrameHub,
    private val log: (String) -> Unit = {},
    private val onViewers: (Int) -> Unit = {},
) {
    private var server: ServerSocket? = null
    private val sessions = CopyOnWriteArrayList<Session>()

    val localPort: Int get() = server?.localPort ?: port

    fun start() {
        val s = ServerSocket()
        s.reuseAddress = true
        s.bind(InetSocketAddress(port))
        server = s
        Thread({ acceptLoop(s) }, "rtsp-accept").apply { isDaemon = true }.start()
    }

    fun stop() {
        server?.close()
        server = null
        for (s in sessions) s.close()
    }

    private fun acceptLoop(s: ServerSocket) {
        while (!s.isClosed) {
            val sock = try {
                s.accept()
            } catch (e: IOException) {
                break
            }
            val session = Session(sock)
            sessions.add(session)
            Thread({ session.run() }, "rtsp-${sock.inetAddress.hostAddress}").apply { isDaemon = true }.start()
        }
    }

    private fun viewersChanged() = onViewers(sessions.count { it.playing })

    private class Request(val method: String, val url: String, val headers: Map<String, String>) {
        fun header(name: String) = headers[name.lowercase()]
    }

    private inner class Session(private val sock: Socket) {
        private val input = BufferedInputStream(sock.getInputStream())
        private val out = BufferedOutputStream(sock.getOutputStream(), 64 * 1024)
        private val id = Random.nextLong(1L shl 40, 1L shl 48).toString(16)
        private val peer = sock.inetAddress.hostAddress

        // Where RTP goes: interleaved on this connection, or UDP.
        private var tcpChannel = -1
        private var udp: DatagramSocket? = null
        private var udpTarget: InetSocketAddress? = null

        private val queue = ArrayBlockingQueue<Frame>(QUEUE_FRAMES)
        @Volatile private var needKey = true
        @Volatile var playing = false
        @Volatile private var closed = false
        private val sink: (Frame) -> Unit = { f ->
            if (!queue.offer(f)) {
                queue.clear()
                needKey = true
                log("$peer is behind; skipping to the next key frame")
            }
        }

        fun run() {
            try {
                sock.tcpNoDelay = true
                sock.soTimeout = IDLE_TIMEOUT_MS
                log("$peer connected")
                while (!closed) {
                    input.mark(1)
                    val b = input.read()
                    if (b < 0) break
                    if (b == '$'.code) {
                        // RTCP from the viewer, interleaved. Not needed.
                        input.read()
                        val len = (input.read() shl 8) or input.read()
                        skip(input, len)
                        continue
                    }
                    input.reset()
                    val req = readRequest() ?: break
                    if (!handle(req)) break
                }
            } catch (e: IOException) {
                // the viewer went away
            } finally {
                close()
                log("$peer disconnected")
            }
        }

        fun close() {
            if (closed) return
            closed = true
            hub.remove(sink)
            playing = false
            sessions.remove(this)
            udp?.close()
            try {
                sock.close()
            } catch (_: IOException) {
            }
            viewersChanged()
        }

        private fun handle(req: Request): Boolean {
            val cseq = req.header("cseq") ?: "0"
            when (req.method) {
                "OPTIONS" -> reply(cseq, 200, "OK", "Public: OPTIONS, DESCRIBE, SETUP, PLAY, GET_PARAMETER, TEARDOWN\r\n")
                "DESCRIBE" -> describe(req, cseq)
                "SETUP" -> setup(req, cseq)
                "PLAY" -> play(cseq)
                "GET_PARAMETER", "SET_PARAMETER" -> reply(cseq, 200, "OK", session())
                "TEARDOWN" -> {
                    reply(cseq, 200, "OK", session())
                    return false
                }
                else -> reply(cseq, 405, "Method Not Allowed", "")
            }
            return true
        }

        private fun describe(req: Request, cseq: String) {
            val config = hub.awaitConfig(5000)
            if (config == null) {
                reply(cseq, 503, "Service Unavailable", "")
                return
            }
            val (sps, pps) = config
            val enc = Base64.getEncoder()
            val profile = "%02x%02x%02x".format(sps[1], sps[2], sps[3])
            val sdp = buildString {
                append("v=0\r\n")
                append("o=- $id 1 IN IP4 ${sock.localAddress.hostAddress}\r\n")
                append("s=Sloop Camera\r\n")
                append("c=IN IP4 0.0.0.0\r\n")
                append("t=0 0\r\n")
                append("a=control:*\r\n")
                append("m=video 0 RTP/AVP 96\r\n")
                append("a=rtpmap:96 H264/90000\r\n")
                append("a=fmtp:96 packetization-mode=1;profile-level-id=$profile;")
                append("sprop-parameter-sets=${enc.encodeToString(sps)},${enc.encodeToString(pps)}\r\n")
                append("a=control:trackID=0\r\n")
            }
            val base = if (req.url.endsWith("/")) req.url else req.url + "/"
            reply(cseq, 200, "OK", "Content-Base: $base\r\nContent-Type: application/sdp\r\n", sdp)
        }

        private fun setup(req: Request, cseq: String) {
            val transport = req.header("transport") ?: ""
            val interleaved = Regex("interleaved=(\\d+)-(\\d+)").find(transport)
            val clientPort = Regex("client_port=(\\d+)-(\\d+)").find(transport)
            val answer = when {
                transport.contains("RTP/AVP/TCP") -> {
                    val a = interleaved?.groupValues?.get(1)?.toInt() ?: 0
                    tcpChannel = a
                    "RTP/AVP/TCP;unicast;interleaved=$a-${a + 1}"
                }
                clientPort != null -> {
                    val rtp = clientPort.groupValues[1].toInt()
                    val socket = DatagramSocket()
                    udp = socket
                    udpTarget = InetSocketAddress(sock.inetAddress, rtp)
                    val local = socket.localPort
                    "RTP/AVP;unicast;client_port=$rtp-${rtp + 1};server_port=$local-${local + 1}"
                }
                else -> {
                    reply(cseq, 461, "Unsupported Transport", "")
                    return
                }
            }
            reply(cseq, 200, "OK", "Transport: $answer\r\n" + session())
        }

        private fun play(cseq: String) {
            if (tcpChannel < 0 && udp == null) {
                reply(cseq, 455, "Method Not Valid in This State", "")
                return
            }
            reply(cseq, 200, "OK", session() + "Range: npt=0.000-\r\n")
            if (playing) return
            playing = true
            needKey = true
            hub.add(sink)
            hub.onKeyFrameNeeded()
            viewersChanged()
            Thread({ sendLoop() }, "rtsp-send-$peer").apply { isDaemon = true }.start()
        }

        private fun sendLoop() {
            val packetizer = RtpPacketizer(Random.nextInt())
            try {
                while (!closed) {
                    val f = queue.poll(1, TimeUnit.SECONDS) ?: continue
                    if (needKey) {
                        if (!f.key) continue
                        needKey = false
                    }
                    val packets = packetizer.packetize(f)
                    val target = udpTarget
                    if (target != null) {
                        val socket = udp ?: break
                        for (p in packets) socket.send(DatagramPacket(p, p.size, target))
                    } else {
                        synchronized(out) {
                            for (p in packets) {
                                out.write('$'.code)
                                out.write(tcpChannel)
                                out.write(p.size shr 8)
                                out.write(p.size and 0xFF)
                                out.write(p)
                            }
                            out.flush()
                        }
                    }
                }
            } catch (e: IOException) {
                close()
            } catch (e: InterruptedException) {
                close()
            }
        }

        private fun session() = "Session: $id;timeout=${IDLE_TIMEOUT_MS / 1000}\r\n"

        private fun reply(cseq: String, code: Int, reason: String, headers: String, body: String = "") {
            val bodyBytes = body.toByteArray()
            val head = buildString {
                append("RTSP/1.0 $code $reason\r\n")
                append("CSeq: $cseq\r\n")
                append("Server: Sloop Camera\r\n")
                append(headers)
                if (bodyBytes.isNotEmpty()) append("Content-Length: ${bodyBytes.size}\r\n")
                append("\r\n")
            }
            synchronized(out) {
                out.write(head.toByteArray())
                out.write(bodyBytes)
                out.flush()
            }
        }

        private fun readRequest(): Request? {
            val first = readLine() ?: return null
            val parts = first.split(" ")
            if (parts.size < 3) throw SocketException("bad request line")
            val headers = HashMap<String, String>()
            while (true) {
                val line = readLine() ?: return null
                if (line.isEmpty()) break
                val colon = line.indexOf(':')
                if (colon > 0) headers[line.substring(0, colon).trim().lowercase()] = line.substring(colon + 1).trim()
            }
            headers["content-length"]?.toIntOrNull()?.let { skip(input, it) }
            return Request(parts[0].uppercase(), parts[1], headers)
        }

        private fun readLine(): String? {
            val sb = StringBuilder()
            while (true) {
                val c = input.read()
                if (c < 0) return if (sb.isEmpty()) null else sb.toString()
                if (c == '\n'.code) break
                if (c != '\r'.code) sb.append(c.toChar())
                if (sb.length > 8192) throw SocketException("line too long")
            }
            return sb.toString()
        }
    }

    companion object {
        /** About half a second at 30 fps. */
        const val QUEUE_FRAMES = 15
        const val IDLE_TIMEOUT_MS = 90_000

        private fun skip(input: InputStream, n: Int) {
            var left = n.toLong()
            while (left > 0) {
                val s = input.skip(left)
                if (s <= 0) {
                    if (input.read() < 0) throw IOException("eof")
                    left--
                } else {
                    left -= s
                }
            }
        }
    }
}
