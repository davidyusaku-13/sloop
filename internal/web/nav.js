// Fills in the shared header: who's logged in, and the Users link for admins.
// Pages can await window.sloopMe for the same answer.
window.sloopMe = (async () => {
  const res = await fetch("/api/me");
  if (res.status === 401) {
    location.href = "/login?next=" + encodeURIComponent(location.pathname);
    return new Promise(() => {}); // the page is going away
  }
  const me = await res.json();
  // This script loads in <head>; wait until the header exists.
  if (document.readyState === "loading") {
    await new Promise((done) => document.addEventListener("DOMContentLoaded", done, { once: true }));
  }
  const nav = document.getElementById("nav");
  if (nav && me.login) {
    document.getElementById("who").textContent = `${me.user} (${me.role})`;
    document.getElementById("nav-users").hidden = me.role !== "admin";
    for (const a of nav.querySelectorAll("a")) {
      if (a.getAttribute("href") === location.pathname) a.setAttribute("aria-current", "page");
    }
    nav.hidden = false;
  }
  return me;
})();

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
