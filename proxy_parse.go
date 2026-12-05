package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"rxui/internal/model"
)

// parseShareLink 将常见的分享链接解析为 ChainedProxy（上游代理）。
//
// 支持：
//   - vless://UUID@host:port?params#remark
//   - vmess://base64(json)                （v2rayN 格式）
//   - trojan://password@host:port?params#remark
//   - ss://base64(method:pass)@host:port#remark（SIP002 及旧式整串 base64）
//   - socks://[base64(user:pass)@]host:port、socks5://、http://、https://
//
// 复杂协议（vless/vmess/trojan/ss）会填充 Settings/StreamSettings（原始 Xray JSON）；
// 简单协议（socks/http）仅填充 Host/Port/Username/Password，交由老的构建逻辑生成 outbound。
func parseShareLink(link string) (*model.ChainedProxy, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return nil, fmt.Errorf("分享链接为空")
	}
	lower := strings.ToLower(link)
	switch {
	case strings.HasPrefix(lower, "vmess://"):
		return parseVMessLink(link)
	case strings.HasPrefix(lower, "ss://"):
		return parseSSLink(link)
	case strings.HasPrefix(lower, "vless://"),
		strings.HasPrefix(lower, "trojan://"),
		strings.HasPrefix(lower, "socks://"),
		strings.HasPrefix(lower, "socks5://"),
		strings.HasPrefix(lower, "http://"),
		strings.HasPrefix(lower, "https://"):
		u, err := url.Parse(link)
		if err != nil {
			return nil, fmt.Errorf("链接格式错误: %v", err)
		}
		switch strings.ToLower(u.Scheme) {
		case "vless":
			return parseVLESSURL(u)
		case "trojan":
			return parseTrojanURL(u)
		case "socks", "socks5", "http", "https":
			return parseSimpleURL(u)
		}
	}
	return nil, fmt.Errorf("不支持的分享链接协议（仅支持 vless/vmess/trojan/ss/socks/http）")
}

// ---------- 各协议解析 ----------

func parseVLESSURL(u *url.URL) (*model.ChainedProxy, error) {
	uuid := u.User.Username()
	if uuid == "" {
		return nil, fmt.Errorf("vless 链接缺少 UUID")
	}
	host, port, err := hostPortFromURL(u)
	if err != nil {
		return nil, err
	}
	q := u.Query()

	user := map[string]interface{}{
		"id":         uuid,
		"encryption": firstNonEmpty(q.Get("encryption"), "none"),
	}
	if flow := q.Get("flow"); flow != "" {
		user["flow"] = flow
	}
	settings := map[string]interface{}{
		"vnext": []map[string]interface{}{
			{"address": host, "port": port, "users": []map[string]interface{}{user}},
		},
	}
	stream := buildStreamSettings(q.Get("type"), q.Get("security"), q)
	return buildComplexProxy(model.ProtocolVLESS, host, port, u.Fragment, settings, stream)
}

func parseTrojanURL(u *url.URL) (*model.ChainedProxy, error) {
	password := u.User.Username()
	if password == "" {
		return nil, fmt.Errorf("trojan 链接缺少密码")
	}
	host, port, err := hostPortFromURL(u)
	if err != nil {
		return nil, err
	}
	q := u.Query()

	settings := map[string]interface{}{
		"servers": []map[string]interface{}{
			{"address": host, "port": port, "password": password},
		},
	}
	// trojan 默认走 TLS
	security := firstNonEmpty(q.Get("security"), "tls")
	stream := buildStreamSettings(q.Get("type"), security, q)
	return buildComplexProxy(model.ProtocolTrojan, host, port, u.Fragment, settings, stream)
}

// vmessLink 对应 v2rayN 的 vmess://base64(json) 内层 JSON。
// 字段全部按字符串解析（不同客户端 port/aid 有时是字符串有时是数字）。
type vmessLink struct {
	PS   string      `json:"ps"`
	Add  string      `json:"add"`
	Port interface{} `json:"port"`
	ID   string      `json:"id"`
	Aid  interface{} `json:"aid"`
	Scy  string      `json:"scy"`
	Net  string      `json:"net"`
	Type string      `json:"type"` // header type（tcp/kcp）
	Host string      `json:"host"`
	Path string      `json:"path"`
	TLS  string      `json:"tls"`
	SNI  string      `json:"sni"`
	ALPN string      `json:"alpn"`
	FP   string      `json:"fp"`
}

func parseVMessLink(link string) (*model.ChainedProxy, error) {
	b64 := strings.TrimPrefix(link, "vmess://")
	b64 = strings.TrimPrefix(b64, "vmess://") // 容错
	decoded, err := decodeBase64(b64)
	if err != nil {
		return nil, fmt.Errorf("vmess base64 解码失败: %v", err)
	}
	var m vmessLink
	if err := json.Unmarshal([]byte(decoded), &m); err != nil {
		return nil, fmt.Errorf("vmess JSON 解析失败: %v", err)
	}
	if m.Add == "" || m.ID == "" {
		return nil, fmt.Errorf("vmess 链接缺少地址或 UUID")
	}
	port := toInt(m.Port)
	if port <= 0 {
		return nil, fmt.Errorf("vmess 端口非法")
	}

	settings := map[string]interface{}{
		"vnext": []map[string]interface{}{
			{
				"address": m.Add,
				"port":    port,
				"users": []map[string]interface{}{
					{
						"id":       m.ID,
						"alterId":  toInt(m.Aid),
						"security": firstNonEmpty(m.Scy, "auto"),
					},
				},
			},
		},
	}

	// 把 vmess 字段映射到统一的 query，复用 buildStreamSettings
	q := url.Values{}
	if m.Path != "" {
		q.Set("path", m.Path)
	}
	if m.Host != "" {
		q.Set("host", m.Host)
	}
	if m.SNI != "" {
		q.Set("sni", m.SNI)
	}
	if m.FP != "" {
		q.Set("fp", m.FP)
	}
	if m.ALPN != "" {
		q.Set("alpn", m.ALPN)
	}
	net := firstNonEmpty(m.Net, "tcp")
	switch net {
	case "grpc":
		q.Set("serviceName", m.Path) // vmess 把 grpc serviceName 放在 path
	case "tcp", "kcp":
		if m.Type != "" && m.Type != "none" {
			q.Set("headerType", m.Type)
		}
	}
	security := ""
	switch strings.ToLower(m.TLS) {
	case "tls":
		security = "tls"
	case "reality":
		security = "reality"
	}
	stream := buildStreamSettings(net, security, q)
	return buildComplexProxy(model.ProtocolVMess, m.Add, port, m.PS, settings, stream)
}

func parseSSLink(link string) (*model.ChainedProxy, error) {
	body := strings.TrimPrefix(link, "ss://")

	// 备注（#fragment）
	remark := ""
	if i := strings.Index(body, "#"); i >= 0 {
		remark, _ = url.QueryUnescape(body[i+1:])
		body = body[:i]
	}
	// 去掉插件等查询参数（本面板暂不支持 ss 插件）
	if i := strings.Index(body, "?"); i >= 0 {
		body = body[:i]
	}

	var method, password, host string
	var port int

	if at := strings.LastIndex(body, "@"); at >= 0 {
		// SIP002: base64(method:pass)@host:port（userinfo 也可能是明文）
		userinfo := body[:at]
		if dec, err := decodeBase64(userinfo); err == nil && strings.Contains(dec, ":") {
			userinfo = dec
		}
		mp := strings.SplitN(userinfo, ":", 2)
		if len(mp) != 2 {
			return nil, fmt.Errorf("ss userinfo 格式错误")
		}
		method, password = mp[0], mp[1]
		h, p, err := splitHostPort(body[at+1:])
		if err != nil {
			return nil, err
		}
		host, port = h, p
	} else {
		// 旧式：base64(method:pass@host:port)
		dec, err := decodeBase64(body)
		if err != nil {
			return nil, fmt.Errorf("ss base64 解码失败: %v", err)
		}
		at := strings.LastIndex(dec, "@")
		if at < 0 {
			return nil, fmt.Errorf("ss 链接格式错误")
		}
		mp := strings.SplitN(dec[:at], ":", 2)
		if len(mp) != 2 {
			return nil, fmt.Errorf("ss userinfo 格式错误")
		}
		method, password = mp[0], mp[1]
		h, p, err := splitHostPort(dec[at+1:])
		if err != nil {
			return nil, err
		}
		host, port = h, p
	}

	settings := map[string]interface{}{
		"servers": []map[string]interface{}{
			{"address": host, "port": port, "method": method, "password": password},
		},
	}
	// ss 普通情况下走裸 tcp，无 streamSettings
	return buildComplexProxy(model.ProtocolShadowsocks, host, port, remark, settings, nil)
}

// parseSimpleURL 处理 socks/http 链接，仅回填结构化字段，交由老逻辑构建 outbound。
func parseSimpleURL(u *url.URL) (*model.ChainedProxy, error) {
	host, port, err := hostPortFromURL(u)
	if err != nil {
		return nil, err
	}
	proto := "socks"
	if s := strings.ToLower(u.Scheme); s == "http" || s == "https" {
		proto = "http"
	}
	p := &model.ChainedProxy{
		Protocol: proto,
		Host:     host,
		Port:     port,
		Remark:   u.Fragment,
	}
	if u.User != nil {
		p.Username = u.User.Username()
		p.Password, _ = u.User.Password()
		// 部分客户端把 base64(user:pass) 放在 userinfo
		if p.Password == "" && p.Username != "" {
			if dec, err := decodeBase64(p.Username); err == nil && strings.Contains(dec, ":") {
				mp := strings.SplitN(dec, ":", 2)
				p.Username, p.Password = mp[0], mp[1]
			}
		}
	}
	return p, nil
}

// ---------- streamSettings 构建 ----------

// buildStreamSettings 根据传输类型 network、安全层 security 及查询参数构建 streamSettings。
// query 参数遵循通用分享链接约定：
//
//	type=网络(tcp/ws/grpc/http|h2/kcp/xhttp)  security=none|tls|reality|xtls
//	sni/peer  fp  alpn(逗号分隔)  allowInsecure
//	pbk/sid/spx(reality)  flow(vless 用户级，不在此处)
//	path/host(ws、h2、xhttp)  serviceName/mode(grpc)  headerType/seed(tcp、kcp)
func buildStreamSettings(network, security string, q url.Values) map[string]interface{} {
	network = strings.ToLower(strings.TrimSpace(network))
	if network == "" {
		network = "tcp"
	}
	if network == "h2" {
		network = "http"
	}
	if network == "splithttp" {
		network = "xhttp"
	}
	security = strings.ToLower(strings.TrimSpace(security))

	ss := map[string]interface{}{"network": network}
	if security == "tls" || security == "reality" || security == "xtls" {
		ss["security"] = security
	}

	sni := firstNonEmpty(q.Get("sni"), q.Get("peer"))
	fp := q.Get("fp")
	alpn := q.Get("alpn")

	switch security {
	case "tls", "xtls":
		tls := map[string]interface{}{}
		if sni != "" {
			tls["serverName"] = sni
		}
		if fp != "" {
			tls["fingerprint"] = fp
		}
		if alpn != "" {
			tls["alpn"] = splitComma(alpn)
		}
		if v := q.Get("allowInsecure"); v == "1" || v == "true" {
			tls["allowInsecure"] = true
		}
		ss["tlsSettings"] = tls
	case "reality":
		r := map[string]interface{}{}
		if sni != "" {
			r["serverName"] = sni
		}
		if fp != "" {
			r["fingerprint"] = fp
		}
		if v := q.Get("pbk"); v != "" {
			r["publicKey"] = v
		}
		if v := q.Get("sid"); v != "" {
			r["shortId"] = v
		}
		if v := q.Get("spx"); v != "" {
			r["spiderX"] = v
		}
		ss["realitySettings"] = r
	}

	switch network {
	case "ws":
		w := map[string]interface{}{}
		if p := q.Get("path"); p != "" {
			w["path"] = p
		}
		if h := q.Get("host"); h != "" {
			w["headers"] = map[string]interface{}{"Host": h}
		}
		ss["wsSettings"] = w
	case "grpc":
		g := map[string]interface{}{}
		if sn := q.Get("serviceName"); sn != "" {
			g["serviceName"] = sn
		}
		if q.Get("mode") == "multi" {
			g["multiMode"] = true
		}
		ss["grpcSettings"] = g
	case "http":
		h := map[string]interface{}{}
		if p := q.Get("path"); p != "" {
			h["path"] = p
		}
		if host := q.Get("host"); host != "" {
			h["host"] = splitComma(host)
		}
		ss["httpSettings"] = h
	case "xhttp":
		x := map[string]interface{}{}
		if p := q.Get("path"); p != "" {
			x["path"] = p
		}
		if host := q.Get("host"); host != "" {
			x["host"] = host
		}
		ss["xhttpSettings"] = x
	case "kcp":
		k := map[string]interface{}{}
		if ht := q.Get("headerType"); ht != "" {
			k["header"] = map[string]interface{}{"type": ht}
		}
		if seed := q.Get("seed"); seed != "" {
			k["seed"] = seed
		}
		ss["kcpSettings"] = k
	case "tcp":
		if q.Get("headerType") == "http" {
			header := map[string]interface{}{"type": "http"}
			if host := q.Get("host"); host != "" {
				req := map[string]interface{}{
					"headers": map[string]interface{}{"Host": splitComma(host)},
				}
				if p := q.Get("path"); p != "" {
					req["path"] = splitComma(p)
				}
				header["request"] = req
			}
			ss["tcpSettings"] = map[string]interface{}{"header": header}
		}
	}

	return ss
}

// ---------- 辅助函数 ----------

func buildComplexProxy(proto model.Protocol, host string, port int, remark string, settings, stream map[string]interface{}) (*model.ChainedProxy, error) {
	sb, err := json.Marshal(settings)
	if err != nil {
		return nil, err
	}
	p := &model.ChainedProxy{
		Protocol: string(proto),
		Host:     host,
		Port:     port,
		Remark:   strings.TrimSpace(remark),
		Settings: string(sb),
	}
	if stream != nil {
		stb, err := json.Marshal(stream)
		if err != nil {
			return nil, err
		}
		p.StreamSettings = string(stb)
	}
	return p, nil
}

func hostPortFromURL(u *url.URL) (string, int, error) {
	host := u.Hostname()
	if host == "" {
		return "", 0, fmt.Errorf("链接缺少主机地址")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, fmt.Errorf("链接端口非法")
	}
	return host, port, nil
}

func splitHostPort(s string) (string, int, error) {
	s = strings.TrimSpace(s)
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return "", 0, fmt.Errorf("缺少端口: %s", s)
	}
	host := s[:i]
	port, err := strconv.Atoi(s[i+1:])
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, fmt.Errorf("端口非法: %s", s[i+1:])
	}
	return host, port, nil
}

// decodeBase64 依次尝试标准/URL 安全、有/无填充的 base64 解码。
func decodeBase64(s string) (string, error) {
	s = strings.TrimSpace(s)
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding,
		base64.URLEncoding, base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil {
			return string(b), nil
		}
	}
	return "", fmt.Errorf("非合法 base64")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func splitComma(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// toInt 把 string / float64 / int 等 JSON 数值统一转成 int。
func toInt(v interface{}) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	case json.Number:
		n, _ := x.Int64()
		return int(n)
	}
	return 0
}
