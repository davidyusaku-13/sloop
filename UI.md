# UI parity with Frigate

[PARITY.md](PARITY.md) compares features and [FUNCTIONS.md](FUNCTIONS.md) maps
Frigate's code. This file does the same for the interface: every page of
Frigate's web UI, what is on it and how it behaves, and what Sloop has. It's
a reference for redesigning Sloop's UI, not a plan to copy Frigate's.

- **Frigate:** what its UI has (0.15, `_legacy/web`, React with Tailwind and
  Radix components).
- **Sloop:** ✅ has it, 🟡 partly, ❌ not yet, ➕ Sloop only, ⚙️ only in
  `sloop.yml` (no UI).

## How the screenshots were made

The screenshots in [docs/frigate-ui](docs/frigate-ui) come from Frigate's
real UI, built from `_legacy/web` and run on the mock server of its own
end-to-end tests, at 1440×900 (`desktop/`) and 390×844 (`mobile/`). Next to
each `.jpg` is a `.txt` with the page's visible text. The tour lives in
`_legacy/web/e2e/tour/`. It adds recent reviews and events, and pictures
cropped from Frigate's documentation, because the stock mocks date their
reviews in June and show "Invalid Time". The screenshots aren't in git
(6 MB), so the image links below work once you've made them (about two
minutes):

```sh
cd _legacy/web
npm ci && npm run e2e:build
TOUR_OUT=../../docs/frigate-ui npx playwright test --config e2e/tour/tour.config.ts
```

What the mocks can't show: **video**. Live tiles spin, and review playback
says "No Preview Found". The System charts are also empty because there's no
stats history. For those, see the real screenshots in Frigate's docs (their
blue popovers come from a demo tool, Supademo, not from Frigate):
[live view](_legacy/docs/static/img/live-view.png) and
[review](_legacy/docs/static/img/review-items.png).

## App shell

![Live grid](docs/frigate-ui/desktop/live-grid-stills.jpg)

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Main navigation | Icon rail on the left: Live (with camera groups under it), Review, Explore, Export, Classification. Bottom: Settings menu (gear) and Account menu | ✅ sidebar with icons and words: Live, Review, Events, Masks and zones; at the bottom disk space, Settings (Users, Delay test), theme, account, Log out | Frigate's rail has icons only |
| Phone navigation | Bottom tab bar: Live, Review, Explore, Export, Settings, and a warning icon for system notices ([mobile](docs/frigate-ui/mobile/live-grid-stills.jpg)) | ✅ bottom tab bar: Live, Review, Events, Zones, More (a sheet with the sidebar's bottom part) | |
| Status bar | Bottom bar on every page: CPU and GPU use, detector speed warnings ("Cpu is slow (75.5 ms)"), "3 system notices" | 🟡 disk space with a bar in the sidebar; a red banner on every page when the disk is nearly full | |
| Gear menu | Settings, System metrics, System logs, Configuration editor, Appearance (dark/light/system, color theme), Languages, Documentation, Restart | 🟡 a Settings group in the sidebar: Users, Delay test, and System/Light/Dark | Six color themes: default, blue, green, red, nord, high contrast |
| Account menu | Signed-in user and role, Set password, Log out | ✅ user and role in the sidebar (opens the Account page), Log out | |
| Command menu | Ctrl+K or `/`: search pages, cameras, settings and actions ([shot](docs/frigate-ui/desktop/command-menu.jpg)) | ❌ | |
| Dark mode | Toggle in the gear menu, or follow the system | ✅ System, Light or Dark, saved in the browser | |
| Translations | Many languages | ❌ | `PARITY.md`: skip for now |
| Login page | Separate `login.html` | ✅ `/login` | |
| Access denied page | `/unauthorized` for roles without access | 🟡 viewers get 403 on admin pages | |

## Live

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Camera grid | Tiles with live video; a tile gets a red outline while it tracks an object | 🟡 one tile per camera with MJPEG; a blue outline during motion, green while it tracks an object; Motion and object badges | [desktop](docs/frigate-ui/desktop/live-grid-stills.jpg), [phone](docs/frigate-ui/mobile/live-grid-stills.jpg) |
| Recent alerts strip | A row of the latest alerts above the grid, as short looping videos or stills | ❌ | Setting "Play Alert Videos" |
| Still images instead of video | "Automatic Live View" off: tiles show a still that updates once a minute, and switch to live video only on activity | ❌ | Saves bandwidth with many cameras |
| Camera groups | Named groups (icons under Live in the rail), each with its own grid layout | ❌ | Edit with the pencil icon |
| Grid layout editing | Drag and resize tiles, saved per group in the browser | ❌ | |
| Tile menu (right-click) | Camera name, Turn camera off, Mute/Unmute all, Show stream stats, Debug view ([shot](docs/frigate-ui/desktop/live-grid-context-menu.jpg)) | ❌ | |
| Fullscreen | Button at the bottom right | ❌ | |
| Single camera view | Opens at `/#camera`: Back, History, and at the top right Fullscreen, Camera on/off, Detect on/off, Recording on/off, Snapshots on/off, Audio detection, Transcription, Autotracking, Manual recording, Take snapshot, Camera settings ([shot](docs/frigate-ui/desktop/live-camera.jpg)) | 🟡 `/camera/{name}`: back, live view, badges, status, fullscreen, and Events and Recordings tabs (`#recordings`); no runtime toggles | Toggles act at runtime, without editing the config |
| Stream settings per camera | Pick the stream, audio, low bandwidth mode | ❌ | |
| Debug view | Live frame with boxes, zones, masks, motion boxes and regions drawn on it | ❌ | Old UI: [camera-ui.png](_legacy/docs/static/img/camera-ui.png) |
| Birdseye | All cameras composed into one stream | ❌ | `PARITY.md`: skip for now |
| PTZ controls | Pan, tilt, zoom and presets on the camera view | ❌ | Skip: phones can't move |
| Two-way audio | Push to talk | ❌ | Later |
| Delay test | ❌ | ➕ `/latency` | |

## Review

![Review](docs/frigate-ui/desktop/review-detections.jpg)

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Alerts / Detections / Motion tabs | Toggle at the top left with counts ("Alerts · 2", "Detections · 8") | 🟡 `/review`: Alerts and Detections with counts of unreviewed items; no Motion tab | |
| Review cards | Grid of thumbnails: label icons top left, "10m ago" and the time at the bottom; a looping preview plays on hover | ✅ a grid of thumbnails with label chips and "In progress", the time, "10 min ago" and length, the zones; clicking plays the recording and marks it reviewed. No hover preview | The Events page lists single tracked objects |
| Mark as reviewed | Per item, and "Mark these items as reviewed" below the list; "Show Reviewed" toggle | ✅ per item (and undo), "Mark these as reviewed", "Show reviewed"; marks are per user | |
| Filters | All Cameras (with groups), Last 24 Hours / calendar, Filter (labels, zones, sub labels) | 🟡 camera, and last 24 hours, 7 days or all; in the URL | [calendar](docs/frigate-ui/desktop/review-calendar.jpg), [cameras](docs/frigate-ui/desktop/review-cameras-filter.jpg) |
| Calendar | Month view with a dot on days that have items | 🟡 recordings grouped by day in a list | |
| Activity timeline | Vertical timeline on the right with marks where alerts and detections happened; scroll to move through time | ❌ | |
| Recording view | Click an item: the camera's recording at that time, with Back, Live, cameras, date, filter, Actions (export, share) and Timeline / Events / Detail tabs; previews of the other cameras at the same moment along the bottom ([shot](docs/frigate-ui/desktop/review-item.jpg)) | 🟡 "Play recording" opens the MP4 at the moment in the browser's own player | |
| Timeline scrubbing | Drag the timeline, zoom in and out, jump ±10 s, playback speed up to 8× | ❌ | |
| Motion review | All cameras side by side with a shared playhead, "Motion only" to skip still parts ([shot](docs/frigate-ui/desktop/review-motion.jpg)) | ❌ | |
| Phone layout | Count badges instead of tab names; the timeline stays on the right ([shot](docs/frigate-ui/mobile/review-alerts.jpg)) | ✅ the same page in one column | |

## Explore

![Explore](docs/frigate-ui/desktop/explore.jpg)

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Overview | One row per label (Person, Car, Dog) of recent tracked objects, with a link to see all | ❌ | |
| Search grid | All tracked objects matching filters ([shot](docs/frigate-ui/desktop/explore-person.jpg)) | 🟡 `/events`: a grid of the last 200 per camera, newest first | API: `/api/cameras/{name}/objects` |
| Filters | Cameras, Labels, Dates, More Filters: time of day, zones, sub labels, score, speed, has snapshot, has clip ([shot](docs/frigate-ui/desktop/explore-more-filters.jpg)) | 🟡 camera and object, kept in the URL (`?camera=&label=`) | |
| Object details | Dialog with the snapshot, previous/next arrows, Snapshot and Tracking Details tabs: label (editable), top score, snapshot score, camera, time, description ([shot](docs/frigate-ui/desktop/explore-detail.jpg)) | 🟡 the snapshot opens full size in a new tab | |
| Tracking details | The object's path over the frame, and a timeline of what happened (entered zone, stationary, ...) | ❌ | Sloop saves the entered zones, not a timeline |
| Object actions | Download snapshot or clip, find similar, submit to Frigate+, delete | ❌ | |
| Semantic and similarity search | Search by text ("red car") or by a picture | ❌ | `PARITY.md`: skip |

## Export

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Exports page | Saved clips as cards, search, filter by camera ([shot](docs/frigate-ui/desktop/export.jpg)) | ❌ | |
| Cases | Group exports into named cases ("Package Theft Investigation") | ❌ | |
| Making an export | From the recording view: pick a time range, then name it; runs in the background | ❌ | Sloop can download a whole segment |

## Settings

Frigate edits almost the whole config from the UI: a left menu of groups,
one form page per config section, and a Save button that writes
`config.yml`. Each page links to its docs, and a dot marks camera pages
that override a global setting or have unsaved changes. Camera pages have a camera picker at the top
right. On phones, the menu is a list that opens each page
([shot](docs/frigate-ui/mobile/settings-mobile-menu.jpg)).

![Settings](docs/frigate-ui/desktop/settings-globalRecording.jpg)

Sloop has none of this: everything is set in `sloop.yml` ⚙️. Some pages
write YAML for you to paste: Masks and zones.

| Group | Frigate pages | Sloop today |
|---|---|---|
| UI settings | Live dashboard (automatic live view, alert videos, camera names, aspect ratios, fallback timeout, stored layouts), and more ([shot](docs/frigate-ui/desktop/settings-uiSettings.jpg)) | ❌ |
| Global configuration | Profiles, Camera management (add, delete, clone, turn on/off, reorder: [shot](docs/frigate-ui/desktop/settings-cameraManagement.jpg)), Object detection, Objects, Motion detection, FFmpeg, Recording, Snapshots, Review, Audio detection, Live playback, Timestamp style | ⚙️ `storage:` and per-camera settings; add cameras with `sloop discover` |
| Camera configuration | Object detection, Objects, Motion detection, Motion tuner, Streams, Recording, Snapshots, Masks / Zones, Review, Audio detection, Audio transcription, Birdseye, Live playback, Notifications, Face recognition, License plates, ONVIF, MQTT, Timestamp style | ⚙️ `cameras.<name>`; 🟡 the Masks and zones page draws masks and zones and writes the YAML |
| Masks / Zones | Draw on the live frame, list of zones, motion masks and object masks with add buttons, saved straight to the config ([shot](docs/frigate-ui/desktop/settings-masksAndZones.jpg)) | 🟡 drawing and YAML to copy; no saving, no object masks |
| Motion tuner | Sliders for threshold and contour area, with motion boxes drawn live | ❌ |
| Enrichments | Semantic search, Generative AI, Face recognition, License plates, Object classification, Triggers, Audio transcription | ❌ skipped (`PARITY.md`) |
| System | go2rtc streams, Detection models, Database, MQTT, Birdseye, TLS, Authentication, Networking, Proxy, UI, Logging, Environment variables, Telemetry | ⚙️ `server:`, `auth:`, `detector:` |
| Users | User management (add, reset password, change role: [shot](docs/frigate-ui/desktop/settings-users.jpg)), Roles | ✅ `/users` (admin), `/account` |
| Notifications | Web push: email, cameras, register this device | ❌ |
| Frigate+ | Frigate's paid model service | ❌ skip |
| Maintenance | Media sync, region grid | ❌ |

## System

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Health | Notices (with links to fix them), hardware cards for object detection, hardware acceleration and enrichments, camera streams and connections ([shot](docs/frigate-ui/desktop/system-health.jpg)) | ❌ | |
| General | Charts for detectors, GPUs and NPUs, other processes ([shot](docs/frigate-ui/desktop/system-general.jpg), empty here) | ❌ | |
| Storage | Disk use per camera, and recording bandwidth | 🟡 disk space in the header, per-camera size next to Recordings | |
| Cameras | FPS, CPU and dropped frames per camera ([shot](docs/frigate-ui/desktop/system-cameras.jpg)) | 🟡 online and restart count on each card | |
| "Last refreshed" | Shown at the top right, polling | — | Sloop pushes changes over a WebSocket |

## Admin tools

| Part | Frigate | Sloop | Notes |
|---|---|---|---|
| Config editor | Monaco editor with YAML schema checking: Copy, Save & Restart, Save Only ([shot](docs/frigate-ui/desktop/config-editor.jpg)) | ❌ | `PARITY.md`: later |
| Logs | Tabs per service (Frigate, go2rtc, Nginx, Messages), a table of type, time, tag and message, Copy, Download, Settings ([shot](docs/frigate-ui/desktop/logs.jpg)) | ❌ | `PARITY.md`: later |
| Debug replay | Replay a recording through detection | ❌ | |
| Setup wizard | First start without cameras: account, hardware, first camera | 🟡 `start.ps1` and `sloop discover` | |

## Enrichment pages

Face library, Classification and Chat: skipped like the features behind
them (`PARITY.md`). Screenshots: [faces](docs/frigate-ui/desktop/faces.jpg),
[classification](docs/frigate-ui/desktop/classification.jpg),
[chat](docs/frigate-ui/desktop/chat.jpg).

## Patterns that run through Frigate's UI

These are worth deciding on before a redesign, whether to keep them or not:

- **Pictures first.** Review, Explore and Export are grids of thumbnails
  with the time on top of the picture, not lists of text.
- **One toolbar pattern.** Every page has the same row at the top right:
  cameras, dates, filter, with the same pill-shaped buttons.
- **Time as a vertical rail.** Review and the recording view share a
  scrollable timeline on the right, marked where things happened.
- **The URL holds the state:** `/#front_door`, `/review?id=`,
  `/explore?labels=person`, `/settings?page=cameraDetect&camera=…`. Links
  can be shared and the back button works.
- **Same pages, different chrome on phones.** A bottom tab bar instead of
  the rail, count badges instead of tab names, settings as a list of pages.
- **Edit in place.** Settings write the config, toggles act at runtime, and
  masks and zones are drawn and saved where you see them. Sloop asks you to
  paste YAML and restart.
- **Light theme by default** in the build here, with six color themes and
  dark mode in the gear menu.
