# Feature parity: Frigate vs Sloop

What Frigate has, what Sloop has built, and what's missing. Each area links
to the Frigate code in [FUNCTIONS.md](FUNCTIONS.md), with its function count,
so you can find what to read before porting it. The interface is compared
page by page in [UI.md](UI.md).

Legend:

- **Sloop:** ✅ done, 🟡 partial, ❌ missing, ➕ Sloop only
- **Plan:** **Next** (the next milestones), **Later** (wanted, not soon),
  **Skip** (out of scope, see the README's non-goals)
- **No camera:** 📴 marks work that needs no camera feed at all, real or
  fake. [Work without a camera](#work-without-a-camera) collects them.

Frigate's column comes from its code (function names from `FUNCTIONS.md`)
or docs. Rows marked "Sloop idea" aren't in Frigate.

## Summary

Sloop covers the base layer: pull a camera stream, record it, show it, and
keep it running. On top of that it has Frigate's core idea in part: cheap
motion detection, AI object detection while there's motion, tracking, and
zones. Still missing are detection regions, review items, and most of the
UI ([UI.md](UI.md)).

| Area | Sloop | Plan |
|---|---|---|
| Camera input | 🟡 | Next / Later |
| Motion detection | ✅ | |
| Object detection | 🟡 | Later (accelerators, region grid) |
| Object tracking, zones, masks | 🟡 | Next / Later |
| Recording | 🟡 | Later (export, substreams) |
| Review (alerts and detections) | 🟡 | Next (timeline) |
| Snapshots and thumbnails | 🟡 | Next |
| Live view | 🟡 | Later |
| Web UI | 🟡 | Ongoing |
| API | 🟡 | Ongoing |
| Login and TLS | 🟡 | Later (reverse proxy auth) |
| Notifications and integrations | ❌ | Later |
| Metrics and logs | 🟡 | Later |
| Audio detection | ❌ | Later |
| PTZ cameras | ❌ | Skip for now |
| Enrichments (search, faces, plates, GenAI) | ❌ | Skip |
| Setup, discovery, deployment | ➕ | Later (run at startup, backup) |

## Camera input

Frigate: [frigate/camera](FUNCTIONS.md#frigatecamera) (26),
[frigate/video](FUNCTIONS.md#frigatevideo) (21),
`ffmpeg_presets.py` in [frigate](FUNCTIONS.md#frigate)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| RTSP and HTTP inputs through ffmpeg | ✅ | ✅ | |
| Reconnect with backoff when a stream drops | ✅ | ✅ | |
| Restart a stream that stalls without closing | ✅ (watchdog) | ✅ | |
| Several inputs per camera with roles (detect, record) | ✅ | ❌ (one input) | Later (Sloop Camera's one stream is fast enough for both) |
| Phone camera app | ❌ (third-party apps) | ➕ (Sloop Camera in `android/`: low-delay RTSP, recovers when the camera drops; signed APK in releases) | |
| Hardware-accelerated decoding (Intel, NVIDIA, AMD, Pi) | ✅ | ❌ | Later |
| ffmpeg presets per camera brand | ✅ | ❌ | Later |
| Restream through go2rtc (RTSP, WebRTC) | ✅ | ❌ | Later |
| Turn cameras on and off while running | ✅ | ❌ | Later |

## Motion detection

Frigate: [frigate/motion](FUNCTIONS.md#frigatemotion) (10)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Low-cost motion detection on a scaled-down frame | ✅ | ✅ (`internal/motion`, a Go port of `ImprovedMotionDetector`, on the live preview) | |
| Tuning: threshold, contour area, contrast | ✅ | ✅ (`motion:` per camera) | |
| Recalibrates after sudden light changes | ✅ | ✅ | |
| Motion on and off, with an off delay | ✅ (`mqtt_off_delay`) | ✅ (`motion.start` and `motion.end` events, `off_delay`) | |
| Motion periods saved and shown on recordings | ✅ (per segment `motion` count) | ✅ (periods in the catalog; segments marked in the UI) | |
| Skip frames where too much changed (`skip_motion_threshold`) | ✅ (off by default) | ❌ | Later |
| Motion masks | ✅ | ✅ (Frigate's relative coordinates; drawn on the Masks page) | |

Unlike Frigate, Sloop ignores boxes while the detector calibrates, and seeds
the contrast history from the first frame instead of 0-255, so a camera
coming online doesn't report motion. It also counts motion only from the
second frame in a row: a lone frame, usually noise in a dim scene, neither
starts a motion period nor keeps one from ending.

## Object detection

Frigate: [frigate/object_detection](FUNCTIONS.md#frigateobject_detection) (24),
[frigate/detectors](FUNCTIONS.md#frigatedetectors) (220)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Run detection only on areas with motion | ✅ | ✅ (regions around tracked objects and motion, ported from Frigate; when a region is as tall as the 640 px preview, the whole frame is checked instead) | |
| Region grid: learn object sizes per part of the frame, scan busy regions at startup | ✅ | ❌ | Later |
| CPU detector | ✅ (TFLite) | ✅ (YOLOX-Nano through ONNX Runtime, loaded without cgo) | |
| GPU and accelerator detectors | ✅ (14 plugins: OpenVINO, TensorRT, Coral, ONNX, ROCm, Hailo, RKNN, more) | ❌ | Later (ONNX Runtime with DirectML and CUDA covers most) |
| Pick models and label maps | ✅ | ❌ | Next |
| Object filters (min and max size, score) | ✅ | ✅ (`detect.filters.<label>`: `min_score`, `min_area`, `max_area` as shares of the frame) | |
| False-positive check on the median score (`threshold`) | ✅ | ❌ (an object must be seen in 2 frames in a row instead) | Later |
| Detect stationary objects | ✅ | ❌ | Later |

## Object tracking, zones, masks

Frigate: [frigate/track](FUNCTIONS.md#frigatetrack) (63)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Follow an object across frames | ✅ (Norfair by default, or centroid) | ✅ (port of the centroid tracker; every detection is used, and centers more than 0.3 of the frame apart never match) | Norfair later, if needed |
| Zones (only alert when an object enters an area) | ✅ | ✅ (Frigate's format: `coordinates`, `objects`, `inertia`, `loitering_time`, `friendly_name`, `enabled`; the bottom center of the box must be inside; drawn on the Masks and zones page) | |
| Zone filters, speed zones (`filters`, `distances`, `speed_threshold`) | ✅ | ❌ | Later |
| Object masks | ✅ | ❌ | Later |
| Loitering time and speed estimation | ✅ | ❌ | Later |

## Recording

Frigate: [frigate/record](FUNCTIONS.md#frigaterecord) (66), `storage.py` in
[frigate](FUNCTIONS.md#frigate), [frigate/db](FUNCTIONS.md#frigatedb) (12),
[migrations](FUNCTIONS.md#migrations) (82)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Continuous recording without re-encoding | ✅ | ✅ (MP4 segments) | |
| Record audio | ✅ | ✅ (optional) | |
| Delete recordings after N days | ✅ (per camera) | ✅ (global, with per-camera overrides) | |
| Keep only segments with motion or objects | ✅ (`record.continuous.days` and `record.motion.days`) | 🟡 (motion: `continuous_days` next to `retain_days`; objects need object detection) | |
| Longer retention for alerts and detections | ✅ | ✅ (`record.alerts.retain` and `record.detections.retain`: `days`, `mode` all, motion or active_objects; review items expire after the same days) | |
| Pre-capture and post-capture around events | ✅ | ✅ (`pre_capture`, `post_capture`, 5 s by default; Sloop keeps whole segments, 60 s by default, where Frigate's are 10 s) | |
| Delete oldest recordings when the disk is nearly full | ✅ | ✅ (`min_free_gb`, checked every minute) | |
| Cap the total size of recordings | ❌ | ➕ (`max_size_gb`) | |
| Recordings database | ✅ (SQLite) | ✅ (SQLite index of segments, rebuilt from the files when missing) | |
| Recordings per day | ✅ | ✅ (`/recordings/days`, grouped list in the UI) | |
| Export a clip or timelapse | ✅ | ❌ | Later |
| Substream recording with its own retention | ✅ | ❌ | Later |

## Review: alerts and detections

Frigate: [frigate/review](FUNCTIONS.md#frigatereview) (23),
[frigate/events](FUNCTIONS.md#frigateevents) (25), `timeline.py` in
[frigate](FUNCTIONS.md#frigate)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Review items: alerts vs detections | ✅ | ✅ (`internal/review`, a port of the review maintainer and `severity.py`: `review.alerts` and `review.detections` with `labels`, `required_zones`, `cutoff_time`; held detections after an alert; a thumbnail per item) | |
| Tracked objects (events) with start, end, label | ✅ | ✅ (`/api/cameras/{name}/objects`, the Events page and each camera's Events tab, link to the moment in the recording) | |
| Per-object timeline | ✅ | ❌ | Later |
| Skip stationary objects and ones that never moved | ✅ (`stationary`, `position_changes`) | ❌ (Sloop doesn't track either yet; a parked car would stay an alert) | Later |
| Mark reviewed | ✅ (per user) | ✅ (per user, `POST /api/review/reviewed`) | |

## Snapshots and thumbnails

Frigate: [frigate/output](FUNCTIONS.md#frigateoutput) (55), parts of
[frigate/util](FUNCTIONS.md#frigateutil) (393)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Latest frame per camera | ✅ | ✅ (`/snapshot/{name}`) | |
| Best snapshot per detected object, with box | ✅ | ✅ (Frigate's `is_better_thumbnail` rule; the clean preview frame is saved and the page draws the box) | |
| Thumbnails and timeline previews | ✅ | ❌ | Later |

## Live view

Frigate: go2rtc, `web/src` live components in [web/src](FUNCTIONS.md#websrc)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Live view in the browser | ✅ (WebRTC, MSE, jsmpeg) | 🟡 (MJPEG at 15 fps) | Later (WebRTC through go2rtc) |
| Full frame rate, low delay | ✅ | 🟡 | 0.29 s with Sloop Camera at 15 fps; full rate later |
| Live audio and two-way talk | ✅ | ❌ | Later |
| Birdseye (all cameras in one view) | ✅ | ❌ | Skip for now |

## Web UI

Frigate: [web/src](FUNCTIONS.md#websrc) (1,077 functions, React). Every
page and its parts are compared in [UI.md](UI.md); this table is the
summary.

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| App shell: icon rail, phone tab bar, status bar, command menu | ✅ | 🟡 (sidebar and phone tab bar, disk space in the sidebar; no command menu) | Later 📴 |
| Live camera grid with status | ✅ (groups, editable layout, tile menu) | 🟡 (one tile per camera, motion and object outlines, object badges) | Later |
| Single camera view with runtime toggles | ✅ | 🟡 (`/camera/{name}`: live view, fullscreen, Events and Recordings tabs; no toggles) | Later |
| Recordings list and playback | ✅ (timeline scrubbing) | 🟡 (a list grouped by day) | Next (timeline) |
| Review page | ✅ | 🟡 (Alerts and Detections tabs with counts, cards with thumbnails, camera and time filters, Mark as reviewed; no timeline or motion review) | Next (timeline) |
| Explore page (tracked objects) | ✅ | 🟡 (Events page: every camera's events, filtered by camera and object) | Later (more filters) |
| Exports page | ✅ | ❌ | Later |
| Settings and config editor | ✅ (`config_save`, `config_raw`) | ❌ (Masks and zones page writes YAML to paste) | Later 📴 |
| Add Camera wizard | ✅ | ❌ (`sloop discover` instead) | Later |
| System metrics and logs pages | ✅ (`Logs`) | ❌ | Later 📴 |
| Phone layout | ✅ | ✅ | |
| Dark mode | ✅ (toggle, or follow the system) | ✅ (System, Light or Dark) | |
| Color themes | ✅ (six) | ❌ | Later 📴 |
| Install as an app (PWA) | ✅ | ❌ | Later 📴 |
| Translations | ✅ (`load_i18n`) | ❌ | Skip for now (needs no camera if picked up) |

## API

Frigate: [frigate/api](FUNCTIONS.md#frigateapi) (327),
[frigate/comms](FUNCTIONS.md#frigatecomms) (177)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| REST API | ✅ (hundreds of endpoints) | 🟡 (cameras, live view, recordings, motion, users, storage) | Grows with each feature |
| Internal event bus | ✅ (`Dispatcher` in `frigate/comms`) | ✅ (`internal/events`: camera, storage, and login events) | |
| WebSocket for live updates | ✅ | ✅ (`/api/ws`: snapshot, then camera and storage events) | |
| Frigate-compatible API | n/a | ❌ | Undecided 📴 (would let Frigate apps such as viewers work with Sloop) |
| API documentation (OpenAPI) | ✅ (`docs/static/frigate-api.yaml`) | ❌ | Later 📴 |
| Public health check | ✅ (`is_healthy`, at `/api/`) | ❌ | Later 📴 |

## Login and TLS

Frigate: `frigate/api/auth.py` in [frigate/api](FUNCTIONS.md#frigateapi)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Users and passwords | ✅ | ✅ (bcrypt, `sloop user` commands, admin created on first start) | |
| Change your own password in the web UI | ✅ (`update_password`, `SetPasswordDialog`) | ✅ (Account page; keeps this session, signs out the others) | |
| Manage users in the web UI | ✅ (`create_user`, `delete_user`, `get_users`) | ✅ (Users page, admins only) | |
| Roles (admin, viewer) | ✅ (`require_role`) | ✅ (admin and viewer; always at least one admin) | |
| Limit a viewer to some cameras | ✅ (`User.get_allowed_cameras`) | ❌ | Later 📴 |
| See and end your sessions | ❌ (not found) | ❌ (`sloop user passwd` ends all of a user's sessions) | Sloop idea, later 📴 |
| Block repeated wrong passwords | ✅ | ✅ (5 tries per 15 minutes per address) | |
| TLS | ✅ | ✅ (self-signed by default, or your own certificate; on when open to the network) | |
| Redirect http:// to https:// | ❌ | ➕ (same port) | |
| Reverse proxy auth | ✅ | ❌ | Later 📴 |

## Notifications and integrations

Frigate: [frigate/comms](FUNCTIONS.md#frigatecomms) (177)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| MQTT | ✅ (`MqttClient`) | ❌ | Later 📴 (camera status and disk space need no camera) |
| Home Assistant integration | ✅ | ❌ | Later (through MQTT) |
| Web push notifications | ✅ (`register_notifications`) | ❌ | Later 📴 |
| Alert when a camera goes offline | 🟡 (tracks offline state and publishes it over MQTT: `CameraWatchdog._send_roles_offline`; no notification found) | ❌ | Sloop idea, later 📴 |
| HomeKit | ✅ (through go2rtc) | ❌ | Skip |
| Frigate+ models | ✅ | ❌ | Skip (Frigate's paid service) |

## Metrics and logs

Frigate: [frigate/stats](FUNCTIONS.md#frigatestats) (53),
[frigate/service_manager](FUNCTIONS.md#frigateservice_manager) (38)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Per-camera status | ✅ | 🟡 (online, restart count) | |
| FPS, CPU, detector speed | ✅ | ❌ | Later |
| Prometheus metrics | ✅ (`/api/metrics`) | ❌ | Later 📴 |
| Storage use per camera | ✅ | ✅ (`/api/storage`, shown in the UI) | |

## Audio detection

Frigate: audio parts of [frigate/data_processing](FUNCTIONS.md#frigatedata_processing) (222)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Detect sounds (speech, bark, glass breaking) | ✅ | ❌ | Later |

## PTZ cameras

Frigate: [frigate/ptz](FUNCTIONS.md#frigateptz) (49)

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| ONVIF pan, tilt, zoom | ✅ | ❌ | Skip for now (phones can't move) |
| Autotracking | ✅ | ❌ | Skip for now |

## Enrichments

Frigate: [frigate/embeddings](FUNCTIONS.md#frigateembeddings) (87),
[frigate/genai](FUNCTIONS.md#frigategenai) (130),
[frigate/data_processing](FUNCTIONS.md#frigatedata_processing) (222)

All of these are non-goals in the README: they need large models and a lot
of memory, which is what Sloop avoids.

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Semantic search | ✅ | ❌ | Skip |
| Face recognition | ✅ | ❌ | Skip |
| License plate recognition | ✅ | ❌ | Skip |
| Bird and custom classification | ✅ | ❌ | Skip |
| GenAI descriptions and chat | ✅ | ❌ | Skip |

## Setup, discovery, deployment

| Feature | Frigate | Sloop | Plan |
|---|---|---|---|
| Runs without Docker | ❌ (Docker or Home Assistant app) | ➕ (single binary, native on Windows) | |
| Find cameras on the network | ❌ (wizard probes an IP you enter) | ➕ (`sloop discover` finds Sloop Camera and IP Webcam phones) | Later (ONVIF discovery for real cameras) |
| One-command start | ❌ | ➕ (`start.ps1`) | |
| Profiles and config overrides | ✅ | ❌ | Skip for now |
| Apply config changes without a restart | 🟡 (`_config_set_in_memory`, profiles) | ❌ | Later 📴 |
| Run at startup, restart after a crash | ❌ (relies on Docker's restart policy) | ❌ | Sloop idea, later 📴 (Windows service, systemd) |
| Back up and restore config, users, certificate | ❌ (not found) | ❌ | Sloop idea, later 📴 |
| Prebuilt downloads | ✅ (Docker images) | ✅ (GitHub Releases for Windows, Linux, Pi, macOS) | |
| Memory use, one camera | Hundreds of MB to GB, plus the Docker VM on Windows | About 11 MB for Sloop, plus ffmpeg | |

## Work without a camera

Everything marked 📴 above, in one place. None of these need a camera feed,
real or fake.

| Task | Section | Source |
|---|---|---|
| Limit a viewer to some cameras | Login and TLS | Frigate |
| See and end your sessions | Login and TLS | Sloop idea |
| Reverse proxy auth | Login and TLS | Frigate |
| Command menu | Web UI | Frigate |
| Color themes | Web UI | Frigate |
| Settings and config editor | Web UI | Frigate |
| Logs page | Web UI | Frigate |
| Install as an app (PWA) | Web UI | Frigate |
| Translations (if no longer skipped) | Web UI | Frigate |
| API documentation (OpenAPI) | API | Frigate |
| Public health check | API | Frigate |
| Frigate-compatible API (undecided) | API | Sloop idea |
| MQTT and Home Assistant | Notifications and integrations | Frigate |
| Web push notifications | Notifications and integrations | Frigate |
| Alert when a camera goes offline | Notifications and integrations | Sloop idea |
| Prometheus metrics | Metrics and logs | Frigate |
| Apply config changes without a restart | Setup, discovery, deployment | Frigate (partly) |
| Run at startup, restart after a crash | Setup, discovery, deployment | Sloop idea |
| Back up and restore | Setup, discovery, deployment | Sloop idea |

## Suggested order

1. ~~**Motion detection:** port `frigate/motion`, run it on the preview
   frames, and mark segments that contain motion.~~ Done, with masks.
   ~~Then: keep only segments with motion.~~ Done (`continuous_days`).
2. ~~**Storage safety:** delete the oldest recordings when the disk is nearly
   full, and retain per camera.~~ Done.
3. ~~**Object detection on CPU:** ONNX model, run only where motion is.~~
   Done (YOLOX-Nano, with regions).
4. ~~**Tracking and events:** follow objects, and save events with snapshots.~~
   Done.
5. ~~**Review UI:** alerts and detections~~, done. Left: timeline playback.
6. ~~**Login**~~ and ~~**TLS**~~ Done. Then **MQTT and notifications**.

Frigate's code isn't fully mapped here. The counts come from `FUNCTIONS.md`
(tests left out), and the feature list comes from Frigate's docs
(`_legacy/docs/docs/configuration/`). "Not found" means a search of
`FUNCTIONS.md` turned up nothing, not that Frigate certainly lacks it.
