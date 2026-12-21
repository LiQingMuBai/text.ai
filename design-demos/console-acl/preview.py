#!/usr/bin/env python3
"""Render the real agent console (web/admin) with mock data so the new
"Access control" settings group can be screenshotted without a running server.

The console boots for real (admin.js, admin.css, theme.css) — only the network
is stubbed: every /api/v1/** call is answered from MOCKS below and WebSocket is
neutralised, so the settings page paints exactly as it does in production.

Usage:  python3 preview.py
Writes  ../../console-acl-preview.png        (1440x900, light)
        ../../console-acl-mobile-preview.png (390x844, full page)
"""
import functools
import http.server
import pathlib
import socketserver
import threading

WEB = pathlib.Path(__file__).resolve().parents[2] / 'web'
OUT = pathlib.Path(__file__).resolve().parents[2]

MOCKS = {
    '/api/v1/auth/me': {
        'agent': {'username': 'admin', 'displayName': '王敏', 'role': 'admin', 'status': 'online'},
        'companyName': '星野科技',
    },
    '/api/v1/admin/site-config': {
        'navigation': [
            {'target': 'inbox'}, {'target': 'settings'}, {'target': 'dashboard'},
            {'target': 'knowledge'}, {'target': 'reports'}, {'target': 'audit'},
        ],
        'showVisitorIp': True,
        'ticketEnabled': True,
        'emergencyStopEnabled': True,
        'autoReplyEnabled': False,
        'consoleIpRestricted': True,
        'consoleIpAllowlist': ['203.0.113.0/24', '198.51.100.7', '2001:db8::/32'],
    },
    '/api/v1/widget/config': {
        'ticketEnabled': True, 'intakePaused': False, 'emergencyStopEnabled': True,
    },
    '/api/v1/agent/conversations': {'conversations': []},
    '/api/v1/agent/agents': {'agents': []},
    '/api/v1/agent/stats': {
        'open': 0, 'queued': 0, 'onlineAgents': 1, 'busy': 0, 'offline': 0, 'visitors': 0,
    },
    '/api/v1/agent/lead-config': {'enabled': False, 'fields': [], 'rules': []},
    '/api/v1/agent/channel-config': {},
    '/api/v1/agent/channel-status': {},
    '/api/v1/admin/database': {'enabled': False, 'driver': '', 'status': ''},
    '/api/v1/agent/canned-replies': {'replies': []},
}

INIT = """
localStorage.setItem('textai.token', 'preview-token');
localStorage.setItem('textai.locale', 'zh-CN');
// Neutralise the realtime socket: the preview never receives frames.
window.WebSocket = function () {
  return { close: function () {}, send: function () {}, readyState: 3,
           set onopen(v) {}, set onmessage(v) {}, set onclose(v) {}, set onerror(v) {} };
};
if (navigator.serviceWorker) navigator.serviceWorker.register = function () { return Promise.resolve(); };
if (window.Notification) window.Notification.requestPermission = function () { return Promise.resolve('denied'); };
"""


class Handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=str(WEB), **kwargs)

    def log_message(self, *args):
        pass


def serve():
    httpd = socketserver.TCPServer(('127.0.0.1', 0), Handler)
    threading.Thread(target=httpd.serve_forever, daemon=True).start()
    return httpd.server_address[1]


def main():
    port = serve()
    base = 'http://127.0.0.1:%d' % port

    from playwright.sync_api import sync_playwright

    import json

    with sync_playwright() as p:
        b = p.chromium.launch()
        pg = b.new_page(viewport={'width': 1440, 'height': 900}, device_scale_factor=2)

        def route(route):
            path = route.request.url.split('?')[0]
            path = path[len(base):] if path.startswith(base) else path
            body = MOCKS.get(path, {})
            route.fulfill(status=200, content_type='application/json', body=json.dumps(body))

        pg.route('**/api/v1/**', route)
        pg.add_init_script(INIT)
        pg.goto(base + '/admin/')
        pg.wait_for_selector('#app:not([hidden])', timeout=8000)
        pg.wait_for_timeout(500)

        # Open Settings from the rail, then the new "Access control" group.
        pg.eval_on_selector_all(
            '#topnav button',
            "els => els[1] && els[1].click()",
        )
        pg.wait_for_timeout(400)
        pg.click('#cfg-nav button[data-section="access"]')
        pg.wait_for_timeout(400)

        pg.screenshot(path=str(OUT / 'console-acl-preview.png'))

        pg.set_viewport_size({'width': 390, 'height': 844})
        pg.wait_for_timeout(300)
        pg.screenshot(path=str(OUT / 'console-acl-mobile-preview.png'), full_page=True)

        b.close()

    print('wrote', OUT / 'console-acl-preview.png')
    print('wrote', OUT / 'console-acl-mobile-preview.png')


if __name__ == '__main__':
    main()
