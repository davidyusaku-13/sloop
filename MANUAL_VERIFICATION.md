# Manual verification

What to check by hand on the real camera after the 2026-11-30 work: the
app shell, Review, recordings kept around alerts and detections, and
detection regions. Everything else has been tested in Go, on replays of
recordings, and on a test Sloop with an offline camera. These steps cover
the parts only a live camera can show.

Sloop listens on `127.0.0.1:5080` in `sloop.yml`, so everything happens on
this PC at <http://127.0.0.1:5080>.

## Before you start

1. Open Sloop Camera on the phone, point it where you walk past, and
   leave it running.

## Start Sloop

2. In the `sloop` folder, run `.\start.ps1` and leave the window open.
3. Wait for `sloop is running` in the window.
   - The first start moves the recordings database to schema 6. An older
     Sloop build can't open it after that.
   - Check that the log has no `error` lines, and that object detection
     loaded (no line saying it's off for lack of the model or ONNX
     Runtime).

## App shell (about 2 minutes)

4. Open <http://127.0.0.1:5080>.
   - [ ] The sidebar shows Live, Review, Events, and Masks and zones; at
     the bottom, disk space, Settings (Users, Delay test), the theme
     buttons, your name and Log out.
   - [ ] System, Light and Dark switch the theme, and the choice stays
     after a reload.
5. Click the camera tile.
   - [ ] Its page opens at `/camera/phone`, with the large live view.
   - [ ] The Events and Recordings tabs both load, and Recordings shows how
     much space the camera's recordings use.
   - [ ] The fullscreen button works.
   - [ ] Back returns to Live.
6. Make the browser window narrow (under about 760 px wide).
   - [ ] The sidebar becomes a tab bar along the bottom: Live, Review,
     Events, Zones, More. More opens a sheet with the rest.

## Review and live detection (about 5 minutes)

7. Open **Review** in the sidebar.
8. Walk into view, stay about 10 seconds, then leave.
   - [ ] Within a few seconds, an alert appears with "In progress" and your
     picture, and the Alerts tab counts it.
   - [ ] On Live, the camera's tile gets a green outline and a Person badge
     while you're in view.
9. Stay out of view for about a minute.
   - [ ] The alert ends: "In progress" goes away and it shows how long it
     lasted. That's about 40 s after you left.
10. Click the alert's picture.
    - [ ] The recording plays from just before you came in.
    - [ ] Back on Review, the alert is marked reviewed and no longer counted.
      "Show reviewed" brings it back, dimmed.
11. Optional: walk past twice, about 10 seconds apart.
    - [ ] That's one alert, not two.
12. Open **Events**.
    - [ ] Each time you walked past is an event with a snapshot and its box.

## Optional: zones

`sloop.yml` has no zones, so badges just say "Person". To try a zone:

13. On **Masks and zones**, choose **Zone** under Draw, click around an
    area such as the desk, and copy the lines it gives you into `sloop.yml`
    under the camera.
14. Restart Sloop, then walk into the zone.
    - [ ] The badge says "Person in" and the zone's name, and the alert
      lists the zone.

## Not needed now

- **Recordings kept around alerts:** this only shows once recordings pass
  `retain_days` (3 days). Then, recordings with an alert stay for 10 days
  while the ones around them are deleted. It was checked on a copy of the
  recordings database.
- **`continuous_days`:** safe to turn on from about 2026-12-03.

## If something's wrong

Note the step and what you saw, and copy any `error` lines from the
Sloop window.
