"""Serve a production build entirely through browser interception, without a running server."""
import os
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

DIST = Path(os.getenv("UI_DIST", Path(__file__).resolve().parents[1] / "dist")).resolve()
BASE = "https://panel.test/"


def preview(page, name):
    if os.getenv("UI_PREVIEW"):
        page.screenshot(path=Path(os.environ["UI_PREVIEW"]) / f"Rx-ui-{name}.png", animations="disabled")


def check_width(page, width):
    page.set_viewport_size({"width": width, "height": 860})
    page.evaluate("() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (
        page.url, width, page.evaluate("document.documentElement.scrollWidth"))


def run(browser):
    page = browser.new_page(viewport={"width": 1360, "height": 860}, timezone_id="Asia/Shanghai")
    page.set_default_timeout(5000)
    errors, mutations, unknown_files = [], [], []
    page.on("pageerror", lambda error: errors.append(str(error)))
    status = {
        "cpu": {"cores": 8, "percent": 24.5}, "memory": {"total": 8 * 2**30, "used": 5 * 2**30},
        "load": [0.12, 0.26, 0.31], "uptime": 2030239, "panelUptime": 293,
        "xray": {"running": True, "disabled": False, "version": "Xray 26.04", "desired": True},
        "singBox": {"running": True}, "traffic": {"up": 14 * 2**30, "down": 43 * 2**30},
        "inboundCount": 26,
    }
    events = [
        {"time": "2026-11-01 01:15:00", "type": "manual-stop", "message": "手动停止 Xray", "level": "WARN"},
        {"time": "2026-11-01 01:32:42", "type": "process-exit", "message": "Xray 进程退出", "level": "ERROR"},
        {"time": "2026-11-01 01:32:48", "type": "watchdog", "message": "自动重启成功", "level": "INFO"},
        {"time": "2026-11-01 01:55:52", "type": "manual-start", "message": "手动启动成功", "level": "INFO"},
    ]
    usage = {"up": 2**27, "down": 2**25, "total": 2**30, "expiryTime": 0}
    inbounds = [{**usage, "id": i, "tag": f"inbound-{i}", "listen": "", "port": 10000 + i,
                 "protocol": "vmess", "remark": f"东京 · 线路 {i:02}", "enable": i % 3 != 0,
                 "settings": "{}", "streamSettings": "{}", "sniffing": "{}"} for i in range(1, 27)]
    clients = [{**usage, "id": 1, "inboundId": 1, "remark": "工作站 A", "enable": True,
                "uuid": "f0649538-0d57-4e76-9334-d530243e3369"}]
    fixtures = {
        "/system/status": status, "/xray/events": events, "/xray/status": status["xray"],
        "/traffic": [], "/inbounds": inbounds, "/clients": clients,
        "/certificates": [], "/certificates/acme/status": {}, "/certificates/expiring": [],
        "/settings": {"webPort": "54321", "webBasePath": "/", "timeZone": "Asia/Shanghai"},
        "/control/clients": [], "/sing-box/nodes": {"running": False, "nodes": []},
        "/users": [], "/proxies": [],
    }
    failures = set()

    def route(r):
        path = urlsplit(r.request.url).path
        if not r.request.url.startswith(BASE):
            return r.abort()
        if path.startswith("/api/v1/"):
            api = path.removeprefix("/api/v1")
            if r.request.method != "GET":
                mutations.append((api, r.request.post_data_json))
                return r.fulfill(json={"code": 0, "data": {}})
            if api in failures:
                return r.fulfill(status=503, json={"message": "维护中"})
            if api not in fixtures:
                unknown_files.append(api)
                return r.abort()
            return r.fulfill(json={"code": 0, "message": "ok", "data": fixtures[api]})
        asset = (DIST / (path.lstrip("/") or "index.html")).resolve()
        if DIST not in asset.parents or not asset.is_file():
            unknown_files.append(path)
            return r.abort()
        return r.fulfill(path=asset)

    page.route("**/*", route)
    page.goto(BASE)
    loc = page.locator
    expect(loc(".login-card")).to_be_visible()
    preview(page, "login")
    page.evaluate("localStorage.setItem('token', 'offline-example')")
    page.goto(BASE + "#/")
    expect(loc(".metric").first).to_contain_text("24.5")
    expect(loc(".events li")).to_have_count(4)
    for width in [1360, 1050, 861, 820, 768, 521, 390, 360, 320]:
        check_width(page, width)
        if width in [1360, 390]:
            preview(page, f"dashboard-{width}")
    page.get_by_label("切换导航").click()
    expect(loc(".n-drawer .nav-item")).to_have_count(8)
    page.keyboard.press("Escape")
    expect(loc(".n-drawer")).to_be_hidden()
    check_width(page, 1360)
    page.get_by_label("切换深浅主题").click()
    expect(loc(".dark-mode")).to_be_visible()
    preview(page, "dashboard-dark")
    page.get_by_label("切换深浅主题").click()
    page.get_by_placeholder("搜索事件或消息").fill("进程退出")
    expect(loc(".events li")).to_have_count(1)
    failures.add("/system/status")
    events.append({"time": "2026-11-03", "type": "test", "level": "ERROR", "message": "进程退出"})
    page.get_by_role("button", name="刷新", exact=True).click()
    expect(loc(".n-alert")).to_contain_text("系统状态")
    expect(loc(".events li")).to_have_count(2)
    expect(page.get_by_role("button", name="停止", exact=True)).to_be_disabled()
    failures.clear()
    page.get_by_text("重试", exact=True).click()
    expect(loc(".n-alert")).to_have_count(0)
    page.get_by_role("button", name="停止", exact=True).click()
    expect(page.get_by_text("确定停止？", exact=False)).to_be_visible()
    page.get_by_role("button", name="取消").click()
    page.get_by_role("link", name="入站规则", exact=True).click()
    expect(loc(".rule-list tbody tr")).to_have_count(20)
    preview(page, "inbounds-1360")
    loc(".rule-list input").first.fill("东京 10023")
    expect(loc(".rule-list tbody tr")).to_have_count(1)
    expect(loc(".rule-list tbody tr")).to_contain_text("线路 23")
    page.get_by_text("清除筛选", exact=True).click()
    check_width(page, 390)
    preview(page, "inbounds-390")
    page.get_by_role("button", name="添加", exact=True).click()
    expect(loc(".n-modal")).to_be_visible()
    preview(page, "edit-inbound")
    page.get_by_role("button", name="取消", exact=True).click()
    expect(loc(".n-modal")).to_be_hidden()
    page.get_by_label("切换导航").click()
    loc(".n-drawer .nav-item[href='#/clients']").click()
    expect(loc(".rule-list tbody")).to_contain_text("工作站 A")
    expect(loc(".rule-list tbody")).not_to_contain_text(clients[0]["uuid"])
    page.get_by_label("编辑客户端").click()
    expect(loc(".n-modal")).to_be_visible()
    expect(loc(".n-modal")).to_contain_text("到期时间")
    page.get_by_role("button", name="取消", exact=True).click()
    expect(loc(".n-modal")).to_be_hidden()
    failures.add("/settings")
    page.goto(BASE + "#/settings")
    expect(loc(".n-alert")).to_contain_text("维护中")
    expect(page.get_by_text("保存设置")).to_have_count(0)
    failures.clear()
    page.get_by_text("重试", exact=True).click()
    expect(page.get_by_text("保存设置")).to_be_visible()
    for route_name, title in [
        ("settings", "系统设置"), ("clients", "客户端管理"), ("inbounds", "入站规则"),
        ("certificates", "证书管理"), ("users", "用户管理"),
        ("chained-proxy", "链式代理"), ("quick-deploy", "快速部署"),
    ]:
        page.goto(BASE + "#/" + route_name)
        expect(loc(".workspace-view").get_by_text(title, exact=True).first).to_be_visible()
        for width in [390, 320]:
            check_width(page, width)
        preview(page, f"{route_name}-320")
    assert not unknown_files, unknown_files
    assert not mutations, mutations
    assert not errors, errors
    page.close()


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch(channel=os.getenv("UI_CHROMIUM_CHANNEL"))
        run(browser)
        browser.close()
        print("Rx-ui workspace regression passed")
