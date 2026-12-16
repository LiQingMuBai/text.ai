#!/usr/bin/env python3
"""Render web/platform.html (or a snapshot of it) with mock fleet data so the
platform console can be screenshotted without a server or credentials.

Usage:  python3 preview.py <source.html> <tag>
Writes  shots/<tag>-desk.png (1440x900 viewport) and shots/<tag>-full.png.
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent
SRC = pathlib.Path(sys.argv[1]).resolve()
TAG = sys.argv[2]

BOOT = """    locale = detectLocale();
    applyI18n();
    if (state.token) enterConsole();
    else showLogin();"""

HARNESS = """    // ---- preview harness (mock fleet, no auth) ----
    (function () {
      state.rootDomain = 'masion.work';
      state.companies = [
        { label:'alibaba', name:'阿里巴巴', adminUser:'admin', url:'https://alibaba.masion.work',
          seats:42, seatLimit:50, expiresAt:'2026-12-28', daysLeft:13, expired:false,
          dbDriver:'mysql', dbStatus:'online', dbMessage:'', dbConfigEnabled:true },
        { label:'bytedance', name:'字节跳动', adminUser:'ops', url:'https://bytedance.masion.work',
          seats:88, seatLimit:100, expiresAt:'2027-06-30', daysLeft:197, expired:false,
          dbDriver:'mysql', dbStatus:'online', dbMessage:'', dbConfigEnabled:false },
        { label:'tencent', name:'腾讯云', adminUser:'admin', url:'https://tencent.masion.work',
          seats:12, seatLimit:20, expiresAt:'2026-12-19', daysLeft:4, expired:false,
          dbDriver:'', dbStatus:'', dbMessage:'', dbConfigEnabled:false },
        { label:'meituan', name:'美团', adminUser:'admin', url:'https://meituan.masion.work',
          seats:3, seatLimit:10, expiresAt:'2026-11-30', daysLeft:-15, expired:true,
          dbDriver:'postgres', dbStatus:'degraded', dbMessage:'replica lag 42s', dbConfigEnabled:false },
        { label:'jd', name:'京东', adminUser:'admin', url:'https://jd.masion.work',
          seats:0, seatLimit:0, expiresAt:'', daysLeft:0, expired:false,
          dbDriver:'', dbStatus:'', dbMessage:'', dbConfigEnabled:false },
        { label:'xiaomi', name:'小米', adminUser:'admin', url:'https://xiaomi.masion.work',
          seats:50, seatLimit:50, expiresAt:'2027-03-15', daysLeft:90, expired:false,
          dbDriver:'mysql', dbStatus:'online', dbMessage:'', dbConfigEnabled:false },
        { label:'netease', name:'网易', adminUser:'ops', url:'https://netease.masion.work',
          seats:30, seatLimit:40, expiresAt:'2026-12-31', daysLeft:16, expired:false,
          dbDriver:'mysql', dbStatus:'down', dbMessage:'connect timeout', dbConfigEnabled:false },
        { label:'pdd', name:'拼多多', adminUser:'admin', url:'https://pdd.masion.work',
          seats:7, seatLimit:0, expiresAt:'2027-12-01', daysLeft:351, expired:false,
          dbDriver:'', dbStatus:'', dbMessage:'', dbConfigEnabled:true },
        { label:'baidu', name:'百度', adminUser:'admin', url:'https://baidu.masion.work',
          seats:65, seatLimit:80, expiresAt:'2028-01-20', daysLeft:401, expired:false,
          dbDriver:'mysql', dbStatus:'online', dbMessage:'', dbConfigEnabled:false }
      ];
      locale = 'zh-CN';
      applyI18n();
      $('stamp-time').textContent = '2026-12-15 10:24';
      $('foot-date').textContent = '2026-12-15';
      $('root-rail').textContent = state.rootDomain;
      $('foot-root').textContent = state.rootDomain;
      $('label-suffix').textContent = '.' + state.rootDomain;
      showApp();
      renderAll();
      document.getElementById('login').hidden = true;
    })();"""

html = SRC.read_text(encoding='utf-8')
if BOOT not in html:
    sys.exit('boot anchor not found in ' + str(SRC))
out = html.replace(BOOT, HARNESS)

dest = ROOT / ('preview-%s.html' % TAG)
dest.write_text(out, encoding='utf-8')

shots = ROOT / 'shots'
shots.mkdir(exist_ok=True)

from playwright.sync_api import sync_playwright  # noqa: E402

with sync_playwright() as p:
    b = p.chromium.launch()
    pg = b.new_page(viewport={'width': 1440, 'height': 900}, device_scale_factor=2)
    errors = []
    pg.on('pageerror', lambda e: errors.append(str(e)))
    pg.on('console', lambda m: errors.append('console:' + m.type + ':' + m.text) if m.type == 'error' else None)
    pg.goto(dest.as_uri())
    pg.wait_for_timeout(400)
    pg.screenshot(path=str(shots / (TAG + '-desk.png')))
    pg.screenshot(path=str(shots / (TAG + '-full.png')), full_page=True)
    pg.set_viewport_size({'width': 390, 'height': 844})
    pg.wait_for_timeout(250)
    pg.screenshot(path=str(shots / (TAG + '-mobile.png')), full_page=True)
    b.close()

print('wrote', dest)
print('shots', TAG + '-desk.png', TAG + '-full.png', TAG + '-mobile.png')
if errors:
    print('PAGE ERRORS:')
    for e in errors:
        print('  ', e)
