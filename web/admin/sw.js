/* TextAI console service worker — version 20261219a.
 *
 * The console is realtime and every asset is served with `Cache-Control:
 * no-store`, so this worker deliberately keeps no cache. It exists for two
 * reasons: a fetch handler is what lets the console be installed as an app,
 * and navigations are passed straight to the network so a deploy always rolls
 * out on the next load.
 */
const WORKER_VERSION = '20261219a';

self.addEventListener('install', () => {
  self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});

self.addEventListener('fetch', (event) => {
  // Only navigations go through the worker; API calls, the websocket upgrade
  // and static assets are left to the browser. Passing the navigation to the
  // network keeps the console fresh and never serves a stale shell.
  if (event.request.mode === 'navigate') {
    event.respondWith(fetch(event.request));
  }
});
