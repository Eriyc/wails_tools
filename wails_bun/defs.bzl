"""Public API for Bun-backed Wails helpers."""

load(":private/dev_session.bzl", _wails_bun_dev_session = "wails_bun_dev_session")
load(":private/frontend_dist.bzl", _wails_bun_frontend_dev = "wails_bun_frontend_dev", _wails_bun_frontend_dist = "wails_bun_frontend_dist")
load(":private/macros.bzl", _wails_bun_app = "wails_bun_app")

visibility("public")

wails_bun_frontend_dist = _wails_bun_frontend_dist
wails_bun_frontend_dev = _wails_bun_frontend_dev
wails_bun_dev_session = _wails_bun_dev_session
wails_bun_app = _wails_bun_app

