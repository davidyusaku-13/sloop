# Sloop

A lightweight network video recorder (NVR) with local AI object detection,
written in Go.

Sloop is a port of [Frigate NVR](https://github.com/blakeblackshear/frigate)
built to use less memory and run without Docker. A sloop is a small, light
sailing ship: a lighter frigate.

> **Status:** early. No Sloop code exists yet. This repository currently holds
> the Frigate source as a reference for the port.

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
