// Shared by the Live, camera and Events pages: camera state kept current
// over the WebSocket, and the Events and Recordings lists.
window.Sloop = (() => {
  // Camera state by name, built from the snapshot and updated by events.
  const cams = new Map();

  // labelName turns a model label into words: cell_phone becomes "Cell phone".
  function labelName(label) {
    const words = label.replace(/_/g, " ");
    return words.charAt(0).toUpperCase() + words.slice(1);
  }

  // zoneName is a zone's friendly_name from sloop.yml, or its name in words.
  function zoneName(camName, zone) {
    const cam = cams.get(camName);
    const z = cam && (cam.zones || []).find((z) => z.name === zone);
    return (z && z.friendly_name) || labelName(zone);
  }

  function formatSeconds(s) {
    s = Math.max(1, Math.round(s));
    return s < 60 ? `${s} s` : `${Math.floor(s / 60)} min ${s % 60} s`;
  }

  function formatDuration(seconds) {
    const h = Math.floor(seconds / 3600), m = Math.round((seconds % 3600) / 60);
    return h ? `${h} h ${m} min` : `${m} min`;
  }

  const formatBytes = (n) => window.sloopFormatBytes(n);

  function el(tag, props = {}, ...children) {
    const e = Object.assign(document.createElement(tag), props);
    e.append(...children);
    return e;
  }

  function emptyItem(text) {
    return el("li", { className: "empty", textContent: text });
  }

  // status describes whether a camera is live, for its status line.
  function status(cam) {
    if (cam.online) return { cls: "status online", text: cam.recording ? "Live, recording" : "Live", title: "" };
    const text = cam.retryAt
      ? `Offline, retrying in ${Math.max(1, Math.round((cam.retryAt - Date.now()) / 1000))} s`
      : "Offline, reconnecting";
    return { cls: "status offline", text, title: cam.reason || "" };
  }

  // badges are the camera's object badges: one per label and zone, with a
  // count when several are in view, like "Person ×2" or "Person in Front door".
  function badges(name) {
    const cam = cams.get(name);
    const groups = new Map();
    for (const o of (cam && cam.objects && cam.objects.seen) || []) {
      const zones = (o.zones || []).map((z) => zoneName(name, z)).join(", ");
      const key = labelName(o.label) + (zones ? ` in ${zones}` : "");
      if (!groups.has(key)) groups.set(key, []);
      groups.get(key).push(o);
    }
    return [...groups].map(([key, objs]) => el("span", {
      className: "object-badge",
      textContent: key + (objs.length > 1 ? ` ×${objs.length}` : ""),
      title: objs.map((o) => `Score ${Math.round(o.score * 100)}%, since ${new Date(o.since).toLocaleTimeString()}`).join("\n"),
    }));
  }

  // eventItem shows one tracked object: its snapshot with the box it was
  // found in, what and when, the zones it entered, and a link into the
  // recording at that moment.
  function eventItem(camName, o, { showCamera = false } = {}) {
    const cam = encodeURIComponent(camName);
    const li = el("li", { className: "event" });
    if (o.snapshot) {
      const src = `/api/cameras/${cam}/objects/${encodeURIComponent(o.id)}/snapshot.jpg`;
      const snap = el("a", { className: "snap", href: src, target: "_blank", title: "Open the snapshot" },
        el("img", { src, loading: "lazy", alt: `Snapshot of ${labelName(o.label).toLowerCase()}` }));
      if (o.box) {
        const b = el("span", { className: "box" });
        Object.assign(b.style, { left: `${o.box.x * 100}%`, top: `${o.box.y * 100}%`, width: `${o.box.w * 100}%`, height: `${o.box.h * 100}%` });
        snap.append(b);
      }
      li.append(snap);
    } else {
      li.append(el("div", { className: "snap none", textContent: "No snapshot" }));
    }
    const start = new Date(o.start);
    const when = start.toDateString() === new Date().toDateString()
      ? start.toLocaleTimeString()
      : start.toLocaleString(undefined, { weekday: "short", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", second: "2-digit" });
    const info = el("div", { className: "info" },
      el("strong", { textContent: `${labelName(o.label)}, ${Math.round(o.score * 100)}%` }),
      el("span", { className: "meta", textContent: (showCamera ? `${camName} · ` : "") + `${when}, for ${formatSeconds((new Date(o.end) - start) / 1000)}` }),
    );
    if (o.zones && o.zones.length) {
      info.append(el("span", { textContent: "Entered " + o.zones.map((z) => zoneName(camName, z)).join(", ") }));
    }
    if (o.recording) {
      info.append(el("a", {
        href: `/recordings/${cam}/${o.recording.file}#t=${Math.max(0, Math.floor(o.recording.offset - 2))}`,
        textContent: "Play recording",
      }));
    } else {
      info.append(el("span", { className: "hint", textContent: missingRecording(o.end) }));
    }
    li.append(info);
    return li;
  }

  // missingRecording says why there's no recording to play: a segment is
  // indexed within a couple of minutes, so after that it has been deleted.
  function missingRecording(end) {
    return end && Date.now() - new Date(end) > 3 * 60e3 ? "Recording deleted" : "Recording not ready yet";
  }

  async function fetchEvents(name, limit = 50) {
    const res = await fetch(`/api/cameras/${encodeURIComponent(name)}/objects?limit=${limit}`);
    if (!res.ok) throw new Error(`objects: ${res.status}`);
    return res.json();
  }

  // loadEvents lists a camera's latest tracked objects.
  async function loadEvents(name, list) {
    let objs;
    try {
      objs = await fetchEvents(name);
    } catch {
      list.replaceChildren(emptyItem("Couldn't load events"));
      return;
    }
    if (!objs.length) {
      list.replaceChildren(emptyItem("No events yet"));
      return;
    }
    list.replaceChildren(...objs.map((o) => eventItem(name, o)));
  }

  // loadRecordings lists the days with recordings; each day opens to its
  // segments. Days that were open stay open when the list reloads.
  async function loadRecordings(name, list) {
    const open = new Set([...list.querySelectorAll("details[open]")].map((d) => d.dataset.date));
    const cam = encodeURIComponent(name);
    let days;
    try {
      days = await (await fetch(`/api/cameras/${cam}/recordings/days`)).json();
    } catch {
      list.replaceChildren(emptyItem("Couldn't load recordings"));
      return;
    }
    if (!days.length) {
      list.replaceChildren(emptyItem("No recordings yet"));
      return;
    }
    list.replaceChildren(...days.map((d) => {
      const day = el("details", { className: "day" });
      day.dataset.date = d.date;
      const label = new Date(d.date + "T00:00:00").toLocaleDateString(undefined, { weekday: "short", day: "numeric", month: "short", year: "numeric" });
      day.append(el("summary", {
        textContent: `${label}: ${formatDuration(d.seconds)}, ${formatBytes(d.size)}` +
          (d.motion_segments ? `, motion in ${d.motion_segments}` : "") +
          Object.entries(d.objects || {}).map(([l, n]) => `, ${labelName(l).toLowerCase()} in ${n}`).join(""),
      }));
      const segs = el("ul");
      day.append(segs);
      day.addEventListener("toggle", () => { if (day.open) loadDay(cam, d.date, segs); });
      if (open.has(d.date)) day.open = true;
      return el("li", {}, day);
    }));
  }

  async function loadDay(cam, date, list) {
    list.replaceChildren(emptyItem("Loading..."));
    const from = new Date(date + "T00:00:00");
    const to = new Date(from);
    to.setDate(to.getDate() + 1);
    const q = `from=${encodeURIComponent(from.toISOString())}&to=${encodeURIComponent(to.toISOString())}&limit=5000`;
    try {
      const segments = await (await fetch(`/api/cameras/${cam}/recordings?${q}`)).json();
      list.replaceChildren(...segments.map((s) => {
        const t = (d) => new Date(d).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit", second: "2-digit" });
        const a = el("a", { href: `/recordings/${cam}/${s.file}`, textContent: `${t(s.start)} to ${t(s.end)} (${formatBytes(s.size)})` });
        if (s.motion) a.append(el("span", { className: "tag", textContent: "Motion" }));
        for (const l of s.objects || []) a.append(el("span", { className: "tag object", textContent: labelName(l) }));
        return el("li", {}, a);
      }));
    } catch {
      list.replaceChildren(emptyItem("Couldn't load this day"));
    }
  }

  // apply updates the camera state from one WebSocket message.
  function apply(msg) {
    const cam = msg.camera && cams.get(msg.camera);
    switch (msg.type) {
      case "snapshot":
        cams.clear();
        for (const c of msg.data.cameras) cams.set(c.name, { ...c });
        window.sloopStorage(msg.data.storage);
        break;
      case "camera.online":
        if (cam) Object.assign(cam, { online: true, reason: "", retryAt: 0 });
        break;
      case "camera.offline":
        if (cam) Object.assign(cam, { online: false, reason: msg.data.reason });
        break;
      case "camera.restarting":
        if (cam) Object.assign(cam, { online: false, retryAt: Date.now() + msg.data.retry_in_seconds * 1000 });
        break;
      case "storage.status":
      case "storage.low":
      case "storage.ok":
        window.sloopStorage(msg.data);
        break;
      case "motion.start":
        if (cam) cam.motion = { ...cam.motion, active: true, since: msg.time };
        break;
      case "motion.end":
        if (cam) cam.motion = { ...cam.motion, active: false };
        break;
      case "object.start":
        if (cam && cam.objects) {
          const o = msg.data.object;
          cam.objects.seen = [...cam.objects.seen.filter((s) => s.id !== msg.data.id), { id: msg.data.id, label: o.label, score: o.score, since: msg.time, zones: [] }];
        }
        break;
      case "object.update":
        if (cam && cam.objects) {
          cam.objects.seen = cam.objects.seen.map((s) => s.id === msg.data.id ? { ...s, zones: msg.data.current_zones } : s);
        }
        break;
      case "object.end":
        if (cam && cam.objects) cam.objects.seen = cam.objects.seen.filter((s) => s.id !== msg.data.id);
        break;
    }
  }

  // connect keeps a WebSocket open, applies each message and then passes it
  // to onMessage. onDown is called when Sloop stops answering.
  function connect(onMessage, onDown = () => {}) {
    let retryDelay = 1000;
    const open = () => {
      const ws = new WebSocket(`${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/api/ws`);
      ws.onopen = () => { retryDelay = 1000; };
      ws.onmessage = (e) => {
        const msg = JSON.parse(e.data);
        apply(msg);
        onMessage(msg);
      };
      ws.onclose = async () => {
        // A refused connection may mean the session ended, for example after
        // a password change. /api/me tells us; it answers 401 then.
        try {
          if ((await fetch("/api/me")).status === 401) {
            location.href = "/login?next=" + encodeURIComponent(location.pathname);
            return;
          }
        } catch {
          onDown();
        }
        setTimeout(open, retryDelay);
        retryDelay = Math.min(retryDelay * 2, 30000);
      };
    };
    open();
  }

  return { cams, labelName, zoneName, status, badges, eventItem, fetchEvents, loadEvents, loadRecordings, emptyItem, el, connect, missingRecording };
})();
