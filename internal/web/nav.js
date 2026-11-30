// The app shell on every page except the login page: a sidebar on wide
// screens, a tab bar and a More sheet on phones, disk space, the theme, and
// who's logged in. Pages can await window.sloopMe for the logged-in user.

// Apply the saved theme before the page paints, so it doesn't flash.
const savedTheme = localStorage.getItem("sloop-theme");
if (savedTheme === "light" || savedTheme === "dark") document.documentElement.dataset.theme = savedTheme;

// Icons from Lucide (lucide.dev, ISC license), 24×24 outline.
const ICONS = {
  video: '<path d="m16 13 5.223 3.482a.5.5 0 0 0 .777-.416V7.87a.5.5 0 0 0-.752-.432L16 10.5"/><rect x="2" y="6" width="14" height="12" rx="2"/>',
  images: '<path d="m22 11-1.296-1.296a2.4 2.4 0 0 0-3.408 0L11 16"/><path d="M4 8a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2"/><circle cx="13" cy="7" r="1" fill="currentColor"/><rect x="8" y="2" width="14" height="14" rx="2"/>',
  hexagon: '<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/>',
  users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><path d="M16 3.128a4 4 0 0 1 0 7.744"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><circle cx="9" cy="7" r="4"/>',
  "log-out": '<path d="m16 17 5-5-5-5"/><path d="M21 12H9"/><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/>',
  ellipsis: '<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>',
  timer: '<line x1="10" x2="14" y1="2" y2="2"/><line x1="12" x2="15" y1="14" y2="11"/><circle cx="12" cy="14" r="8"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>',
  moon: '<path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"/>',
  monitor: '<rect width="20" height="14" x="2" y="3" rx="2"/><line x1="8" x2="16" y1="21" y2="21"/><line x1="12" x2="12" y1="17" y2="21"/>',
  "arrow-left": '<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>',
  maximize: '<path d="M8 3H5a2 2 0 0 0-2 2v3"/><path d="M21 8V5a2 2 0 0 0-2-2h-3"/><path d="M3 16v3a2 2 0 0 0 2 2h3"/><path d="M16 21h3a2 2 0 0 0 2-2v-3"/>',
  bell: '<path d="M10.268 21a2 2 0 0 0 3.464 0"/><path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .74-1.673C19.41 13.956 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.956-2.738 7.326"/>',
  "circle-user": '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="10" r="3"/><path d="M7 20.662V19a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v1.662"/>',
};

window.sloopIcon = (name) =>
  `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[name]}</svg>`;

// The main pages.
const MAIN = [
  { href: "/", label: "Live", short: "Live", icon: "video", here: (p) => p === "/" || p.startsWith("/camera/") },
  { href: "/review", label: "Review", short: "Review", icon: "bell" },
  { href: "/events", label: "Events", short: "Events", icon: "images" },
  { href: "/masks", label: "Masks and zones", short: "Zones", icon: "hexagon" },
];
const SETTINGS = [
  { href: "/users", label: "Users", icon: "users", admin: true },
  { href: "/latency", label: "Delay test", icon: "timer" },
];
const THEMES = [["system", "System", "monitor"], ["light", "Light", "sun"], ["dark", "Dark", "moon"]];

function isHere(item) {
  return item.here ? item.here(location.pathname) : location.pathname === item.href;
}

function navLink(item, label = item.label) {
  return `<a href="${item.href}"${item.admin ? ' data-admin hidden' : ""}${isHere(item) ? ' aria-current="page"' : ""}>${sloopIcon(item.icon)}<span>${label}</span></a>`;
}

// The bottom of the sidebar, and the More sheet on phones.
function shellFoot() {
  return `
    <div class="disk" title=""><span class="disk-text">Disk</span><span class="disk-bar"><span></span></span></div>
    <p class="side-head">Settings</p>
    ${SETTINGS.map((i) => navLink(i)).join("")}
    <div class="theme" role="group" aria-label="Theme">
      ${THEMES.map(([v, label, icon]) => `<button type="button" data-theme-choice="${v}" aria-label="${label} theme" title="${label}">${sloopIcon(icon)}</button>`).join("")}
    </div>
    <a href="/account" class="who" data-login hidden${location.pathname === "/account" ? ' aria-current="page"' : ""}>${sloopIcon("circle-user")}<span class="who-name">Account</span></a>
    <form method="post" action="/logout" data-login hidden><button type="submit" class="nav-button">${sloopIcon("log-out")}<span>Log out</span></button></form>`;
}

function buildShell() {
  const side = document.createElement("aside");
  side.className = "side";
  side.innerHTML = `
    <a class="brand" href="/">Sloop</a>
    <nav aria-label="Main">${MAIN.map((i) => navLink(i)).join("")}</nav>
    <div class="side-foot">${shellFoot()}</div>`;

  const tabs = document.createElement("nav");
  tabs.className = "tabs";
  tabs.setAttribute("aria-label", "Main");
  tabs.innerHTML = MAIN.map((i) => navLink(i, i.short)).join("") +
    `<button type="button" class="more-open" aria-haspopup="dialog">${sloopIcon("ellipsis")}<span>More</span></button>`;

  const more = document.createElement("dialog");
  more.className = "more";
  more.setAttribute("aria-label", "More");
  more.innerHTML = `<div class="more-body">${shellFoot()}<button type="button" class="more-close">Close</button></div>`;

  const warn = Object.assign(document.createElement("div"), { id: "warn", role: "alert", hidden: true });
  document.body.prepend(side, tabs, more, warn);
  document.body.classList.add("shell");

  tabs.querySelector(".more-open").addEventListener("click", () => more.showModal());
  more.querySelector(".more-close").addEventListener("click", () => more.close());
  more.addEventListener("click", (e) => { if (e.target === more) more.close(); }); // the backdrop

  for (const b of document.querySelectorAll("[data-theme-choice]")) {
    b.addEventListener("click", () => setTheme(b.dataset.themeChoice));
  }
  showTheme();
}

function setTheme(choice) {
  if (choice === "system") {
    localStorage.removeItem("sloop-theme");
    delete document.documentElement.dataset.theme;
  } else {
    localStorage.setItem("sloop-theme", choice);
    document.documentElement.dataset.theme = choice;
  }
  showTheme();
}

function showTheme() {
  const current = document.documentElement.dataset.theme || "system";
  for (const b of document.querySelectorAll("[data-theme-choice]")) {
    b.setAttribute("aria-pressed", String(b.dataset.themeChoice === current));
  }
}

window.sloopFormatBytes = (n) => {
  if (n >= 1024 ** 4) return (n / 1024 ** 4).toFixed(1) + " TB";
  if (n >= 1024 ** 3) return (n / 1024 ** 3).toFixed(1) + " GB";
  return Math.round(n / 1024 ** 2) + " MB";
};

// sloopStorage shows disk space in the shell, and the warning when the disk
// is nearly full. The Live page calls it on each storage event; other pages
// poll.
window.sloopStorage = (st) => {
  const fmt = window.sloopFormatBytes;
  const used = st.total_bytes ? 1 - st.free_bytes / st.total_bytes : 0;
  for (const d of document.querySelectorAll(".disk")) {
    d.querySelector(".disk-text").textContent = `${fmt(st.free_bytes)} free`;
    d.querySelector(".disk-bar span").style.width = `${Math.round(used * 100)}%`;
    d.classList.toggle("low", Boolean(st.low_space));
    d.title = `${fmt(st.free_bytes)} free of ${fmt(st.total_bytes)}. Recordings use ${fmt(st.used_bytes)}.`;
  }
  const warn = document.getElementById("warn");
  if (!warn) return;
  warn.hidden = !st.low_space;
  if (st.low_space) {
    warn.textContent = `The disk is almost full: ${fmt(st.free_bytes)} free, and Sloop keeps at least ` +
      `${fmt(st.min_free_bytes)} free. It has deleted all the recordings it can. Free up space on the disk, ` +
      `or lower storage.min_free_gb in sloop.yml.`;
  }
};

async function pollStorage() {
  try {
    const res = await fetch("/api/storage");
    if (res.ok) window.sloopStorage(await res.json());
  } catch {}
}

window.sloopMe = (async () => {
  const res = await fetch("/api/me");
  if (res.status === 401) {
    location.href = "/login?next=" + encodeURIComponent(location.pathname);
    return new Promise(() => {}); // the page is going away
  }
  const me = await res.json();
  // This script loads in <head>; wait until the body exists.
  if (document.readyState === "loading") {
    await new Promise((done) => document.addEventListener("DOMContentLoaded", done, { once: true }));
  }
  if (me.login) {
    for (const el of document.querySelectorAll("[data-login]")) el.hidden = false;
    for (const el of document.querySelectorAll(".who-name")) el.textContent = `${me.user} (${me.role})`;
  }
  for (const el of document.querySelectorAll("[data-admin]")) el.hidden = !me.login || me.role !== "admin";
  return me;
})();

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", buildShell, { once: true });
} else {
  buildShell();
}
// The Live page gets storage over its WebSocket; the others ask once a minute.
if (!window.sloopLiveStorage) {
  pollStorage();
  setInterval(pollStorage, 60000);
}

// sloopFetch sends a JSON request and returns the response, throwing an
// Error with the server's message when it fails.
window.sloopFetch = async (method, url, body) => {
  const res = await fetch(url, {
    method,
    headers: body ? { "Content-Type": "application/json" } : {},
    body: body ? JSON.stringify(body) : undefined,
  });
  if (res.status === 401) {
    location.href = "/login?next=" + encodeURIComponent(location.pathname);
    throw new Error("Your login ended. Log in again.");
  }
  if (!res.ok) {
    let msg = `Request failed (${res.status})`;
    try { msg = (await res.json()).error || msg; } catch {}
    throw new Error(msg);
  }
  return res;
};
