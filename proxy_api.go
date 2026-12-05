package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

type proxyUpsertRequest struct {
	Remark   string `json:"remark"`
	Protocol string `json:"protocol"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Enable   *bool  `json:"enable"`
	// Raw 支持直接粘贴 "host:port:user:pass" 形式（socks/http），后端解析后覆盖上面字段
	Raw string `json:"raw"`
	// Link 分享链接（vless:// vmess:// trojan:// ss:// socks:// http://），后端解析后覆盖全部字段
	Link string `json:"link"`
	// Settings / StreamSettings 高级模式：直接提供 outbound 的原始 Xray JSON（配合 Protocol 使用）
	Settings       string `json:"settings"`
	StreamSettings string `json:"streamSettings"`
}

// parseProxyString 解析 "host:port" 或 "host:port:user:pass" 形式的代理串。
// 密码中若含冒号，会被完整保留（最多切 4 段）。
func parseProxyString(s string) (host string, port int, user, pass string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", 0, "", "", fmt.Errorf("代理串为空")
	}
	parts := strings.SplitN(s, ":", 4)
	if len(parts) < 2 {
		return "", 0, "", "", fmt.Errorf("格式应为 host:port 或 host:port:user:pass")
	}
	host = strings.TrimSpace(parts[0])
	port, err = strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, "", "", fmt.Errorf("端口非法: %s", parts[1])
	}
	if len(parts) >= 3 {
		user = parts[2]
	}
	if len(parts) >= 4 {
		pass = parts[3]
	}
	return host, port, user, pass, nil
}

func normalizeProxyProtocol(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	switch p {
	case "http", "https":
		return "http"
	case "", "socks", "socks5":
		return "socks"
	case "vless":
		return "vless"
	case "vmess":
		return "vmess"
	case "trojan":
		return "trojan"
	case "ss", "shadowsocks":
		return "shadowsocks"
	default:
		return "socks"
	}
}

// isComplexProxyProtocol 报告该协议是否为需要 Settings/StreamSettings 的复杂协议。
func isComplexProxyProtocol(p string) bool {
	switch p {
	case "vless", "vmess", "trojan", "shadowsocks":
		return true
	default:
		return false
	}
}

func (req *proxyUpsertRequest) applyTo(p *model.ChainedProxy) error {
	remarkOverride := strings.TrimSpace(req.Remark)
	enable := req.Enable

	switch {
	// 模式一：分享链接 —— 解析后覆盖全部字段（含复杂协议的 settings/streamSettings）
	case strings.TrimSpace(req.Link) != "":
		parsed, err := parseShareLink(req.Link)
		if err != nil {
			return err
		}
		p.Protocol = parsed.Protocol
		p.Host = parsed.Host
		p.Port = parsed.Port
		p.Username = parsed.Username
		p.Password = parsed.Password
		p.Settings = parsed.Settings
		p.StreamSettings = parsed.StreamSettings
		p.Remark = parsed.Remark
		// 链接自带备注可被显式 remark 覆盖
		if remarkOverride != "" {
			p.Remark = remarkOverride
		}
		if enable != nil {
			p.Enable = *enable
		}
		return nil

	// 模式二：高级模式 —— 直接提供原始 outbound JSON（复杂协议）
	case strings.TrimSpace(req.Settings) != "":
		proto := normalizeProxyProtocol(req.Protocol)
		if !isComplexProxyProtocol(proto) {
			return fmt.Errorf("高级 JSON 模式仅适用于 vless/vmess/trojan/shadowsocks")
		}
		if !json.Valid([]byte(req.Settings)) {
			return fmt.Errorf("settings 不是合法 JSON")
		}
		if s := strings.TrimSpace(req.StreamSettings); s != "" && !json.Valid([]byte(s)) {
			return fmt.Errorf("streamSettings 不是合法 JSON")
		}
		p.Protocol = proto
		p.Host = strings.TrimSpace(req.Host)
		p.Port = req.Port
		p.Settings = strings.TrimSpace(req.Settings)
		p.StreamSettings = strings.TrimSpace(req.StreamSettings)
		p.Username, p.Password = "", ""

	// 模式三：host:port:user:pass 粘贴（socks/http）
	case strings.TrimSpace(req.Raw) != "":
		host, port, user, pass, err := parseProxyString(req.Raw)
		if err != nil {
			return err
		}
		p.Protocol = normalizeProxyProtocol(req.Protocol)
		if isComplexProxyProtocol(p.Protocol) {
			return fmt.Errorf("复杂协议请使用分享链接或高级 JSON 模式")
		}
		p.Host, p.Port, p.Username, p.Password = host, port, user, pass
		p.Settings, p.StreamSettings = "", ""

	// 模式四：结构化 host/port（socks/http）
	default:
		p.Protocol = normalizeProxyProtocol(req.Protocol)
		if isComplexProxyProtocol(p.Protocol) {
			return fmt.Errorf("复杂协议请使用分享链接或高级 JSON 模式")
		}
		if strings.TrimSpace(req.Host) == "" {
			return fmt.Errorf("主机地址不能为空")
		}
		if req.Port <= 0 || req.Port > 65535 {
			return fmt.Errorf("端口非法")
		}
		p.Host = strings.TrimSpace(req.Host)
		p.Port = req.Port
		p.Username = req.Username
		p.Password = req.Password
		p.Settings, p.StreamSettings = "", ""
	}

	if remarkOverride != "" {
		p.Remark = remarkOverride
	}
	if enable != nil {
		p.Enable = *enable
	}
	return nil
}

func handleGetProxies(c *gin.Context) {
	var proxies []model.ChainedProxy
	db.Order("id asc").Find(&proxies)
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": proxies})
}

func handleCreateProxy(c *gin.Context) {
	var req proxyUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	proxy, err := createProxy(&req)
	if err != nil {
		c.JSON(400, gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(201, gin.H{"code": 0, "message": "创建成功", "data": proxy})
}

func handleUpdateProxy(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req proxyUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	proxy, err := updateProxy(id, &req)
	if err != nil {
		if errors.Is(err, errProxyNotFound) {
			c.JSON(404, gin.H{"code": 1, "message": err.Error()})
			return
		}
		c.JSON(400, gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "更新成功", "data": proxy})
}

func handleDeleteProxy(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := deleteProxy(id); err != nil {
		// 记录已删除，但重载出错时告知调用方
		c.JSON(200, gin.H{"code": 0, "message": "删除成功，但 Xray 重载失败: " + err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "删除成功"})
}

// handleSetClientProxy 设置或清除某客户端的连锁代理。
// body: {"proxyId": <id> | null}，null 表示恢复直连（不走代理）。
func handleSetClientProxy(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		ProxyID *int `json:"proxyId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	if err := setClientProxy(id, req.ProxyID); err != nil {
		if errors.Is(err, errClientNotFound) {
			c.JSON(404, gin.H{"code": 1, "message": err.Error()})
			return
		}
		c.JSON(400, gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "设置成功"})
}

// ===== 用户管理 API =====
