# Sloop

[![CI](https://github.com/davidyusaku-13/sloop/actions/workflows/ci.yml/badge.svg?branch=port)](https://github.com/davidyusaku-13/sloop/actions/workflows/ci.yml)

A lightweight network video recorder (NVR) with local AI object detection,
written in Go.

Sloop is a port of [Frigate NVR](https://github.com/blakeblackshear/frigate)
built to use less memory and run without Docker. A sloop is a small, light
sailing ship: a lighter frigate.

> **Status:** early. Sloop records cameras, shows a live view, and detects
> motion and objects. Review pages and notifications aren't ported yet.

## Quick start

You need [ffmpeg](https://ffmpeg.org/) on your PATH (on Windows:
`winget install Gyan.FFmpeg`). Then either:

- **Download** a package for Windows, Linux, Raspberry Pi (linux-arm64), or
  macOS from [Releases](https://github.com/davidyusaku-13/sloop/releases),
  and unpack it. `SHA256SUMS` lists each package's checksum. Run
  `sloop.exe version` to see which version you have.
- **Build from source** with [Go](https://go.dev/dl/) 1.26+: clone this
  repository, and `start.ps1` builds Sloop for you.

To use an Android phone as a camera, start
[Sloop Camera](#sloop-camera-android-app) (tap **Start streaming**) or IP
Webcam (tap **Start server**), and keep the phone on the same Wi-Fi as your
computer. Then run:

```powershell
.\start.ps1
```

It builds Sloop (in a source checkout), finds the phone on your network,
writes `sloop.yml`, and starts the server. Open http://127.0.0.1:5080 for
the live view and recordings. Recordings are saved as MP4 segments in
`recordings/<camera>/`.

On first start, Sloop creates the user `admin` and prints its password once
in the terminal. Save it, or change it right away (see [Login](#login)).

If the phone gets a new IP address, run `.\start.ps1 -Discover` to find it
again (this replaces `sloop.yml`). To find cameras without starting the
server, run `.\sloop.exe discover`.

For other cameras, copy `sloop.example.yml` to `sloop.yml` and set the
camera's RTSP URL.

## Sloop Camera (Android app)

`android/` holds Sloop Camera, an app that turns an Android phone (8.0 or
newer) into an RTSP camera. It's built for low delay: about 0.3 s from the
camera to the screen on a Galaxy A5 (2017), where IP Webcam's H.264 stream
took 1 to 2 s. It sends 1280x720 at 30 fps and 4 Mbit/s, and keeps
streaming with the screen off.

Download `sloop-camera-<version>.apk` from
[Releases](https://github.com/davidyusaku-13/sloop/releases) on the phone
and open it; Android asks once to allow installing apps from your browser.
Releases are signed with the same key, so a newer one installs over the
old one and keeps its settings.

To build it yourself instead, with the phone on USB (USB debugging on) and
the Android SDK installed:

```powershell
cd android
.\gradlew.bat installDebug
```

A build of your own is signed with your debug key, so switching between it
and a release APK means uninstalling first.

Open Sloop Camera and tap **Start streaming**. `start.ps1` and
`sloop discover` find it on port 8554. If a phone runs both apps, Sloop
Camera is picked. You can also set the address the app shows, such as
`rtsp://192.168.1.4:8554/camera`, as the camera's URL in `sloop.yml`. Only
one app can use the camera, so stop IP Webcam first. The stream has no
password yet: anyone on your Wi-Fi can watch it.

## Motion detection

Sloop checks each camera's live preview for motion 5 times a second, with
a port of Frigate's motion detector in plain Go. The camera's tile shows
**Motion** while something moves, and recordings with motion are marked
in the camera's Recordings list. Motion counts once it shows in two frames
in a row, so a flicker of noise in a dark scene doesn't. A motion period ends 30 seconds
after the last movement.

It learns the scene first, so motion starts showing about 10 seconds after
a camera comes online, and again after a sudden change of light, which it
treats as a new scene rather than motion. Tune it per camera under
`motion:` in `sloop.yml` (see `sloop.example.yml`).

To ignore an area, such as a screen or a busy road, draw a mask on the
**Masks** page: click the corners on the live picture, copy the result into
`sloop.yml`, and restart Sloop. Masks use Frigate's format, so masks from a
Frigate config work as they are. Motion periods are saved
in `recordings/sloop.db` and are lost if that file is deleted.

The API lists them at `/api/cameras/{name}/motion`, with the same `from`,
`to` and `limit` parameters as `/recordings`.

## Object detection

While there's motion, Sloop checks the live preview for objects with
YOLOX-Nano (Apache-2.0) through Microsoft's ONNX Runtime, about 8 ms a frame
on a CPU. By default it reports people; list more labels under
`detect: objects:` per camera (COCO names like `car`, `dog`, `cell_phone`).
As in Frigate, the model looks at square regions around the motion and the
objects it's following, not the whole frame, so a person far away fills more
of what it sees: in a test, people 55 to 66 pixels tall were found in a
region and missed in the whole frame. When a region would be as tall as the
frame, for someone close to the camera, it checks the whole frame instead.
The camera's tile on the Live page shows what's in view, and recordings
are tagged with it.

Each object is followed across frames, so two people are two events. The
**Events** page shows them from every camera (filter by camera or
object), and a camera's page has its own Events tab. Each event has its
best snapshot, how long it stayed, and a link to the moment it appeared in
the recording.
Snapshots are kept in a `snapshots` folder next to the camera's recordings
and deleted with them. To ignore small or huge boxes, or use another score
for one label, add filters (areas are shares of the frame, so 0.01 is 1%):

```yaml
    detect:
      objects: [person, car]
      filters:
        person: {min_area: 0.01}
        car: {min_score: 0.7, max_area: 0.5}
```

### Zones

A zone is an area of the picture, like a doorway or a driveway, in
Frigate's format. An object is in a zone when the bottom center of its box,
where a person's feet are, is inside it for `inertia` checked frames in a
row (3 by default). The camera's tile then shows "Person in Front door", and
the event lists the zones the object entered. Draw zones on the **Masks
and zones** page, which writes the lines for `sloop.yml`:

```yaml
    zones:
      front_door:
        friendly_name: Front door
        coordinates: 0.1,0.5,0.4,0.5,0.4,1,0.1,1
        objects: [person]   # optional; empty means every label in detect.objects
        loitering_time: 0   # seconds it must stay before it counts
```

### Review

Tracked objects are grouped into review items, as in Frigate. An
**alert** is worth a look: by default a person or a car. Everything else
is a **detection**. An item lasts while such objects keep showing up, and
ends 40 seconds (alerts) or 30 seconds (detections) after the last one, so
someone walking out and back in a moment later is one alert. The **Review**
page lists them with a picture each; opening one plays the recording and
marks it reviewed for you (each user has their own marks). To make only
people at the door alerts:

```yaml
    review:
      alerts:
        labels: [person]
        required_zones: [front_door]   # leave out to count anywhere
      detections:
        enabled: true                  # the rest, like a person on the path
```

Release packages include ONNX Runtime. In a source checkout, `start.ps1`
offers to download it (184 MB, once), or run `sloop fetch`. The model (4 MB)
downloads on first use. Without them Sloop runs as before, without object
detection. The API lists tracked objects at `/api/cameras/{name}/objects`, and their
snapshots at `/api/cameras/{name}/objects/{id}/snapshot.jpg`. Review items
are at `/api/review`.

## Storage

Sloop checks the recordings folder every minute and deletes, oldest first:

- recordings older than `storage.retain_days` (a camera can override it with
  `record.retain_days`)
- recordings without [motion](#motion-detection) older than
  `storage.continuous_days`, when it's set (a camera can override it with
  `record.continuous_days`). Recordings with motion stay until
  `retain_days`. At 4 Mbit/s a camera records about 1.8 GB a day, so with
  `continuous_days: 1` a quiet camera keeps about one day of video, and
  only its motion beyond that.
- the oldest recordings when all of them together pass `storage.max_size_gb`
- the oldest recordings when the disk has less than `storage.min_free_gb`
  free (5 GB by default)

On cameras with [object detection](#object-detection), recordings of
[alerts and detections](#review) are kept longer: 10 days by default, even
past `retain_days` and `continuous_days`, along with 5 seconds before and
after each. As in Frigate, only those segments with motion or objects are
kept. Per camera, in Frigate's format:

```yaml
    record:
      alerts:
        pre_capture: 5
        post_capture: 5
        retain:
          days: 30
          mode: motion   # all, motion (motion or objects), or active_objects
      detections:
        retain:
          days: 3
```

The review items themselves go after the same number of days. When the disk
is nearly full or recordings pass `max_size_gb`, the oldest recordings go
first, whether or not an event keeps them, as in Frigate.

It never deletes the segment a camera is still writing. If the disk stays
full anyway, for example because other files fill it, the web page shows a
warning. Sloop Camera records about 1.8 GB a day; IP Webcam at 1080p about
8 GB an hour, so lowering its resolution makes recordings last much longer.

Sloop keeps an index of the recordings in `recordings/sloop.db` (SQLite),
so the recordings list and its per-day summary load quickly. The MP4 files
stay the source of truth: if the index is deleted or damaged, Sloop rebuilds
it from the files on the next start.

## Login

The web page and API need a login. There are two roles:

- **admin:** everything, including the **Users** page, where admins add and
  remove users, change roles, and reset passwords.
- **viewer:** watches cameras and recordings, and changes their own password
  on the **Account** page.

Sloop always keeps at least one admin, and nobody can remove themselves.
Changes apply right away: a demoted or removed user loses access on their
next click.

You can also manage users from a terminal in the Sloop folder; a running
Sloop picks up changes within a few seconds:

```powershell
.\sloop.exe user list                     # names and roles
.\sloop.exe user add <name>               # a viewer; asks for a password
.\sloop.exe user add <name> -role admin
.\sloop.exe user role <name> viewer       # or admin
.\sloop.exe user passwd <name>            # also signs that user out everywhere
.\sloop.exe user remove <name>
```

If you lock yourself out, `user add <name> -role admin` on the computer
running Sloop always works.

Users and password hashes are stored in `sloop-users.json`. Logins last 30
days. After 5 wrong passwords from one address in 15 minutes, that address
is blocked for 15 minutes.

To turn login off, set `auth.enabled: false` (only sensible when Sloop
listens on 127.0.0.1).

## Watching from your phone

Set `server.listen` to `0.0.0.0:5080` in `sloop.yml` and restart Sloop. It
switches to HTTPS and prints the addresses to open, such as
`https://192.168.1.6:5080`. Windows may ask whether to allow Sloop through
the firewall: allow it on private networks.

Sloop makes its own (self-signed) certificate in `sloop-tls/`, so the
browser warns the first time. To check you're connected to your Sloop and
not something else, compare the certificate's SHA-256 fingerprint in the
browser with the one Sloop prints at startup, then continue. Sloop makes a
new certificate (and the warning comes back once) when this computer's IP
address changes; a fixed address for the PC in your router avoids that.

With your own certificate, set `server.tls.cert_file` and
`server.tls.key_file`. Typing `http://` instead of `https://` redirects to
HTTPS.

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
| `internal/discover/` | Finds Sloop Camera and IP Webcam phones on the local network |
| `internal/live/` | Splits the MJPEG preview into frames and shares them with viewers |
| `internal/record/` | Lists recordings and deletes old ones |
| `internal/web/` | HTTP API, live view, and the web page |
| `android/` | Sloop Camera, the Android camera app (Kotlin) |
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
