/* Service worker: offline reading for saved stories, an offline page, and web push. */
const STATIC = "static-v2", PAGES = "pages-v1", SAVED = "saved-v1";

self.addEventListener("install", (e) => {
  e.waitUntil(caches.open(PAGES).then((c) => c.add("/offline")).catch(() => {}).then(() => self.skipWaiting()));
});
self.addEventListener("activate", (e) => {
  e.waitUntil(caches.keys().then((keys) => Promise.all(keys.filter((k) => ![STATIC, PAGES, SAVED].includes(k)).map((k) => caches.delete(k)))).then(() => self.clients.claim()));
});

self.addEventListener("fetch", (e) => {
  const req = e.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== location.origin) return;
  // Build assets and images: cache first (their URLs never change).
  if (url.pathname.startsWith("/_next/static/") || url.pathname.startsWith("/img/") || url.pathname === "/logo.png") {
    e.respondWith(caches.match(req).then((hit) => hit || fetch(req).then((res) => {
      if (res.ok) { const copy = res.clone(); caches.open(STATIC).then((c) => c.put(req, copy)); }
      return res;
    })));
    return;
  }
  // Pages: network first; when offline use the saved copy, then the offline page.
  if (req.mode === "navigate") {
    e.respondWith(fetch(req).then((res) => {
      if (res.ok) caches.open(SAVED).then((c) => c.match(url.pathname).then((hit) => { if (hit) c.put(url.pathname, res.clone()); }).catch(() => {}));
      return res.clone();
    }).catch(() => caches.match(url.pathname, { ignoreSearch: true }).then((hit) => hit || caches.match("/offline"))));
  }
});

self.addEventListener("push", (e) => {
  let d = {};
  try { d = e.data ? e.data.json() : {}; } catch (err) {}
  e.waitUntil(self.registration.showNotification(d.title || "নতুন খবর", {
    body: d.body || "", icon: "/icon-192.png", badge: "/icon-192.png", image: d.image || undefined, tag: d.tag || undefined, data: { url: d.url || "/" },
  }));
});
self.addEventListener("notificationclick", (e) => {
  e.notification.close();
  const url = (e.notification.data && e.notification.data.url) || "/";
  e.waitUntil(self.clients.matchAll({ type: "window" }).then((list) => {
    for (const c of list) if ("focus" in c) { c.navigate(url); return c.focus(); }
    return self.clients.openWindow(url);
  }));
});
