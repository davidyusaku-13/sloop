# Sloop

A lightweight network video recorder (NVR) with local AI object detection,
written in Go.

Sloop is a port of [Frigate NVR](https://github.com/blakeblackshear/frigate)
built to use less memory and run without Docker. A sloop is a small, light
sailing ship: a lighter frigate.

> **Status:** early. Sloop records cameras and shows a live view. Object
> detection isn't ported yet.

## Quick start

You need [Go](https://go.dev/dl/) 1.26+ and [ffmpeg](https://ffmpeg.org/) on
your PATH (on Windows: `winget install Gyan.FFmpeg`).

```sh
go build -o sloop.exe ./cmd/sloop
cp sloop.example.yml sloop.yml   # then set your camera's URL
./sloop.exe
```

Open http://127.0.0.1:5080 for the live view and recordings. Recordings are
saved as MP4 segments in `recordings/<camera>/`.

To use an Android phone as a camera, install IP Webcam, tap **Start server**,
and use `rtsp://<phone-ip>:8080/h264_opus.sdp` as the camera URL.

## Goals

- **Light:** a single Go binary with a small memory footprint, so one or two
  cameras run comfortably on a laptop or a Raspberry Pi.
- **Runs anywhere:** native on Windows, Linux, and macOS, without Docker.
- **Phone-friendly:** works well with old phones used as cameras (for example
  through the IP Webcam app on Android), including streams that drop and
  reconnect over Wi-Fi.
- **Local only:** detection, recording, and storage stay on your machine.

## Non-goals (for now)

Sloop doesn't try to match all of Frigate's features. Semantic search, face
recognition, license plate recognition, GenAI descriptions, and most hardware
detector backends are out of scope for the first versions. If you need them,
use Frigate.

## Repository layout

| Path | What it is |
|---|---|
| `cmd/sloop/` | The `sloop` command |
| `internal/config/` | Loads and validates `sloop.yml` |
| `internal/camera/` | Runs ffmpeg per camera, restarts it when the stream drops or stalls |
| `internal/live/` | Splits the MJPEG preview into frames and shares them with viewers |
| `internal/record/` | Lists recordings and deletes old ones |
| `internal/web/` | HTTP API, live view, and the web page |
| `_legacy/` | The Frigate source (MIT), kept as a reference while porting |
| `FUNCTIONS.md` | An index of the functions in `_legacy/`, with one-line descriptions |
| `LICENSE` | MIT, including Frigate's original copyright notice |

## Relationship to Frigate

Sloop is derived from Frigate NVR's MIT-licensed code. It is an independent
project and is not affiliated with or endorsed by Frigate, Inc. "Frigate" is
a trademark of Frigate, Inc.

If you want a mature, full-featured NVR today, use
[Frigate](https://frigate.video).

## License

[MIT](LICENSE)
