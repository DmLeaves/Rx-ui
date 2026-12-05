package main

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"rxui/internal/model"
)

// unmarshal 辅助：把 JSON 字符串解成 map 方便断言
func mustMap(t *testing.T, s string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("非法 JSON: %v\n%s", err, s)
	}
	return m
}

func TestParseVLESSReality(t *testing.T) {
	link := "vless://11111111-2222-3333-4444-555555555555@ex.com:443?encryption=none&security=reality&sni=www.microsoft.com&fp=chrome&pbk=PBKKEY&sid=abcd12&type=tcp&flow=xtls-rprx-vision#节点A"
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	if p.Protocol != "vless" || p.Host != "ex.com" || p.Port != 443 || p.Remark != "节点A" {
		t.Fatalf("基本字段错误: %+v", p)
	}
	st := mustMap(t, p.Settings)
	vnext := st["vnext"].([]interface{})[0].(map[string]interface{})
	user := vnext["users"].([]interface{})[0].(map[string]interface{})
	if user["id"] != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("uuid 错误: %v", user["id"])
	}
	if user["flow"] != "xtls-rprx-vision" {
		t.Fatalf("flow 错误: %v", user["flow"])
	}
	ss := mustMap(t, p.StreamSettings)
	if ss["security"] != "reality" {
		t.Fatalf("security 错误: %v", ss["security"])
	}
	r := ss["realitySettings"].(map[string]interface{})
	if r["publicKey"] != "PBKKEY" || r["shortId"] != "abcd12" || r["serverName"] != "www.microsoft.com" {
		t.Fatalf("realitySettings 错误: %+v", r)
	}
}

func TestParseVLESSWebSocketTLS(t *testing.T) {
	link := "vless://uuid-aaaa@cdn.example.com:443?encryption=none&security=tls&sni=cdn.example.com&type=ws&path=%2Fwspath&host=cdn.example.com#ws节点"
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	ss := mustMap(t, p.StreamSettings)
	if ss["network"] != "ws" || ss["security"] != "tls" {
		t.Fatalf("stream 基础错误: %+v", ss)
	}
	ws := ss["wsSettings"].(map[string]interface{})
	if ws["path"] != "/wspath" {
		t.Fatalf("ws path 错误: %v", ws["path"])
	}
	headers := ws["headers"].(map[string]interface{})
	if headers["Host"] != "cdn.example.com" {
		t.Fatalf("ws host 错误: %v", headers["Host"])
	}
}

func TestParseVMess(t *testing.T) {
	inner := `{"v":"2","ps":"vm节点","add":"1.2.3.4","port":"8080","id":"vmess-uuid","aid":"0","scy":"auto","net":"ws","type":"none","host":"h.com","path":"/vm","tls":"tls","sni":"h.com"}`
	link := "vmess://" + base64.StdEncoding.EncodeToString([]byte(inner))
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	if p.Protocol != "vmess" || p.Host != "1.2.3.4" || p.Port != 8080 || p.Remark != "vm节点" {
		t.Fatalf("基本字段错误: %+v", p)
	}
	st := mustMap(t, p.Settings)
	vnext := st["vnext"].([]interface{})[0].(map[string]interface{})
	if vnext["port"].(float64) != 8080 {
		t.Fatalf("port 错误: %v", vnext["port"])
	}
	user := vnext["users"].([]interface{})[0].(map[string]interface{})
	if user["id"] != "vmess-uuid" || user["security"] != "auto" {
		t.Fatalf("user 错误: %+v", user)
	}
	ss := mustMap(t, p.StreamSettings)
	if ss["network"] != "ws" || ss["security"] != "tls" {
		t.Fatalf("stream 错误: %+v", ss)
	}
	ws := ss["wsSettings"].(map[string]interface{})
	if ws["path"] != "/vm" {
		t.Fatalf("ws path 错误: %v", ws["path"])
	}
}

func TestParseTrojan(t *testing.T) {
	link := "trojan://myPass123@tj.example.com:443?security=tls&sni=tj.example.com&type=grpc&serviceName=gsvc#tj"
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	if p.Protocol != "trojan" || p.Port != 443 {
		t.Fatalf("基本字段错误: %+v", p)
	}
	st := mustMap(t, p.Settings)
	srv := st["servers"].([]interface{})[0].(map[string]interface{})
	if srv["password"] != "myPass123" {
		t.Fatalf("password 错误: %v", srv["password"])
	}
	ss := mustMap(t, p.StreamSettings)
	if ss["network"] != "grpc" || ss["security"] != "tls" {
		t.Fatalf("stream 错误: %+v", ss)
	}
	g := ss["grpcSettings"].(map[string]interface{})
	if g["serviceName"] != "gsvc" {
		t.Fatalf("grpc serviceName 错误: %v", g["serviceName"])
	}
}

func TestParseSSSIP002(t *testing.T) {
	userinfo := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:sspassword"))
	link := "ss://" + userinfo + "@ss.example.com:8388#ss节点"
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	if p.Protocol != "shadowsocks" || p.Host != "ss.example.com" || p.Port != 8388 {
		t.Fatalf("基本字段错误: %+v", p)
	}
	st := mustMap(t, p.Settings)
	srv := st["servers"].([]interface{})[0].(map[string]interface{})
	if srv["method"] != "aes-256-gcm" || srv["password"] != "sspassword" {
		t.Fatalf("ss 参数错误: %+v", srv)
	}
	if p.StreamSettings != "" {
		t.Fatalf("ss 不应有 streamSettings: %s", p.StreamSettings)
	}
}

func TestParseSSLegacy(t *testing.T) {
	whole := base64.StdEncoding.EncodeToString([]byte("chacha20-ietf-poly1305:pw@1.1.1.1:9999"))
	link := "ss://" + whole + "#old"
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	if p.Host != "1.1.1.1" || p.Port != 9999 {
		t.Fatalf("旧式 ss 解析错误: %+v", p)
	}
	st := mustMap(t, p.Settings)
	srv := st["servers"].([]interface{})[0].(map[string]interface{})
	if srv["method"] != "chacha20-ietf-poly1305" || srv["password"] != "pw" {
		t.Fatalf("ss 参数错误: %+v", srv)
	}
}

func TestParseSocksLink(t *testing.T) {
	link := "socks://user1:pass1@127.0.0.1:1080#s"
	p, err := parseShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	if p.Protocol != "socks" || p.Username != "user1" || p.Password != "pass1" || p.Port != 1080 {
		t.Fatalf("socks 解析错误: %+v", p)
	}
	if p.Settings != "" {
		t.Fatalf("socks 应交由老逻辑，Settings 应为空")
	}
}

// TestBuildProxyOutbound_Complex 验证：分享链接 → buildProxyOutbound 生成的 outbound
// 结构对 Xray 合法（tag/protocol/settings/streamSettings 齐备且可序列化）。
func TestBuildProxyOutbound_Complex(t *testing.T) {
	p, err := parseShareLink("vless://uuid-x@ex.com:443?encryption=none&security=reality&sni=a.com&pbk=K&sid=1&type=grpc&serviceName=gs#n")
	if err != nil {
		t.Fatal(err)
	}
	p.ID = 7
	p.Enable = true

	ob := buildProxyOutbound(p)
	if ob == nil {
		t.Fatal("outbound 不应为 nil")
	}
	if ob["tag"] != "proxy-7" {
		t.Fatalf("tag 错误: %v", ob["tag"])
	}
	if ob["protocol"] != "vless" {
		t.Fatalf("protocol 错误: %v", ob["protocol"])
	}
	if _, ok := ob["settings"].(map[string]interface{}); !ok {
		t.Fatalf("settings 类型错误: %T", ob["settings"])
	}
	ss, ok := ob["streamSettings"].(map[string]interface{})
	if !ok || ss["network"] != "grpc" || ss["security"] != "reality" {
		t.Fatalf("streamSettings 错误: %+v", ob["streamSettings"])
	}
	// 整体可序列化为 JSON（Xray 配置写入前提）
	if _, err := json.Marshal(ob); err != nil {
		t.Fatalf("outbound 无法序列化: %v", err)
	}
}

// TestBuildProxyOutbound_Simple 验证 socks/http 旧数据仍走 servers 构建。
func TestBuildProxyOutbound_Simple(t *testing.T) {
	p := &model.ChainedProxy{ID: 3, Protocol: "socks", Host: "1.2.3.4", Port: 1080, Username: "u", Password: "pw", Enable: true}
	ob := buildProxyOutbound(p)
	if ob["protocol"] != "socks" {
		t.Fatalf("protocol 错误: %v", ob["protocol"])
	}
	if _, ok := ob["streamSettings"]; ok {
		t.Fatal("简单代理不应有 streamSettings")
	}
	settings := ob["settings"].(map[string]interface{})
	servers := settings["servers"].([]map[string]interface{})
	if servers[0]["address"] != "1.2.3.4" {
		t.Fatalf("servers 错误: %+v", servers)
	}
}

func TestParseInvalid(t *testing.T) {
	if _, err := parseShareLink("ftp://x"); err == nil {
		t.Fatal("应拒绝不支持的协议")
	}
	if _, err := parseShareLink(""); err == nil {
		t.Fatal("应拒绝空串")
	}
}
