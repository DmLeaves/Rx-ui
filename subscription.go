package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

func handleSubscription(c *gin.Context) {
	host := c.Query("host")
	if host == "" {
		host = c.Request.Host
		if strings.Contains(host, ":") {
			host = strings.Split(host, ":")[0]
		}
	}

	var inbounds []model.Inbound
	db.Where("enable = ?", true).Find(&inbounds)

	links := make([]string, 0)
	for _, inbound := range inbounds {
		link := generateInboundLink(&inbound, host)
		if link != "" {
			links = append(links, link)
		}
	}

	subContent := base64.StdEncoding.EncodeToString([]byte(strings.Join(links, "\n")))
	c.Header("Content-Type", "text/plain")
	c.String(200, subContent)
}

// handleClientSubscription 凭客户端订阅 token 返回「仅该客户端」的订阅链接（base64）。
// 公开访问但需正确 token；token 不存在返回 404，不泄露任何信息。
func handleClientSubscription(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	if token == "" {
		c.String(404, "")
		return
	}
	var client model.Client
	if err := db.Where("sub_token = ?", token).First(&client).Error; err != nil {
		c.String(404, "")
		return
	}
	var inbound model.Inbound
	if err := db.First(&inbound, client.InboundID).Error; err != nil || !inbound.Enable || !client.Enable {
		c.String(404, "")
		return
	}
	link := buildClientLink(&inbound, &client, c.Query("host"))
	c.Header("Content-Type", "text/plain")
	c.String(200, base64.StdEncoding.EncodeToString([]byte(link)))
}

// buildClientLink 为「指定客户端」生成分享链接。连接地址优先取 TLS serverName / ws Host
// （CDN/域名前置场景的真实节点域名），否则回退到传入 host。
func buildClientLink(inbound *model.Inbound, client *model.Client, fallbackHost string) string {
	var streamSettings map[string]interface{}
	if inbound.StreamSettings != "" {
		json.Unmarshal([]byte(inbound.StreamSettings), &streamSettings)
	}
	network, security, wsPath, wsHost, grpcServiceName, sni := "tcp", "none", "", "", "", ""
	if streamSettings != nil {
		if n, ok := streamSettings["network"].(string); ok {
			network = n
		}
		if s, ok := streamSettings["security"].(string); ok {
			security = s
		}
		if ws, ok := streamSettings["wsSettings"].(map[string]interface{}); ok {
			if p, ok := ws["path"].(string); ok {
				wsPath = p
			}
			if h, ok := ws["headers"].(map[string]interface{}); ok {
				if hh, ok := h["Host"].(string); ok {
					wsHost = hh
				}
			}
		}
		if g, ok := streamSettings["grpcSettings"].(map[string]interface{}); ok {
			if sn, ok := g["serviceName"].(string); ok {
				grpcServiceName = sn
			}
		}
		if tls, ok := streamSettings["tlsSettings"].(map[string]interface{}); ok {
			if s, ok := tls["serverName"].(string); ok {
				sni = s
			}
		}
	}

	host := strings.TrimSpace(fallbackHost)
	if sni != "" {
		host = sni
	} else if wsHost != "" {
		host = wsHost
	}
	if strings.Contains(host, ":") {
		host = strings.Split(host, ":")[0]
	}

	remark := client.Remark
	if remark == "" {
		remark = fmt.Sprintf("%s-%d", inbound.Remark, client.ID)
	}

	switch inbound.Protocol {
	case model.ProtocolVMess:
		if strings.TrimSpace(client.UUID) == "" {
			return ""
		}
		obj := map[string]interface{}{
			"v": "2", "ps": remark, "add": host, "port": inbound.Port, "id": client.UUID,
			"aid": 0, "net": network, "type": "none", "host": wsHost, "path": wsPath, "tls": security,
		}
		if network == "grpc" {
			obj["path"] = grpcServiceName
		}
		data, _ := json.Marshal(obj)
		return "vmess://" + base64.StdEncoding.EncodeToString(data)
	case model.ProtocolVLESS:
		if strings.TrimSpace(client.UUID) == "" {
			return ""
		}
		p := url.Values{}
		p.Set("type", network)
		p.Set("security", security)
		if network == "ws" {
			if wsPath != "" {
				p.Set("path", wsPath)
			}
			if wsHost != "" {
				p.Set("host", wsHost)
			}
		}
		if network == "grpc" && grpcServiceName != "" {
			p.Set("serviceName", grpcServiceName)
		}
		if (security == "tls" || security == "xtls") && sni != "" {
			p.Set("sni", sni)
		}
		if client.Flow != "" {
			p.Set("flow", client.Flow)
		}
		return fmt.Sprintf("vless://%s@%s:%d?%s#%s", client.UUID, host, inbound.Port, p.Encode(), url.QueryEscape(remark))
	case model.ProtocolTrojan:
		if strings.TrimSpace(client.Password) == "" {
			return ""
		}
		p := url.Values{}
		if network != "tcp" {
			p.Set("type", network)
		}
		if network == "ws" {
			if wsPath != "" {
				p.Set("path", wsPath)
			}
			if wsHost != "" {
				p.Set("host", wsHost)
			}
		}
		if sni != "" {
			p.Set("sni", sni)
		}
		q := p.Encode()
		if q != "" {
			q = "?" + q
		}
		return fmt.Sprintf("trojan://%s@%s:%d%s#%s", url.QueryEscape(client.Password), host, inbound.Port, q, url.QueryEscape(remark))
	case model.ProtocolShadowsocks:
		return generateInboundLink(inbound, host)
	}
	return ""
}

func generateInboundLink(inbound *model.Inbound, host string) string {
	var settings map[string]interface{}
	json.Unmarshal([]byte(inbound.Settings), &settings)

	var streamSettings map[string]interface{}
	if inbound.StreamSettings != "" {
		json.Unmarshal([]byte(inbound.StreamSettings), &streamSettings)
	}

	network := "tcp"
	security := "none"
	wsPath := ""
	wsHost := ""
	grpcServiceName := ""
	sni := ""

	if streamSettings != nil {
		if n, ok := streamSettings["network"].(string); ok {
			network = n
		}
		if s, ok := streamSettings["security"].(string); ok {
			security = s
		}
		if ws, ok := streamSettings["wsSettings"].(map[string]interface{}); ok {
			if p, ok := ws["path"].(string); ok {
				wsPath = p
			}
			if h, ok := ws["headers"].(map[string]interface{}); ok {
				if hh, ok := h["Host"].(string); ok {
					wsHost = hh
				}
			}
		}
		if grpc, ok := streamSettings["grpcSettings"].(map[string]interface{}); ok {
			if sn, ok := grpc["serviceName"].(string); ok {
				grpcServiceName = sn
			}
		}
		if tls, ok := streamSettings["tlsSettings"].(map[string]interface{}); ok {
			if s, ok := tls["serverName"].(string); ok {
				sni = s
			}
		}
	}

	remark := inbound.Remark
	if remark == "" {
		remark = fmt.Sprintf("%d", inbound.Port)
	}

	switch inbound.Protocol {
	case "vmess":
		clients, ok := settings["clients"].([]interface{})
		if !ok || len(clients) == 0 {
			return ""
		}
		client := clients[0].(map[string]interface{})
		uuid := client["id"].(string)
		alterId := 0
		if aid, ok := client["alterId"].(float64); ok {
			alterId = int(aid)
		}

		obj := map[string]interface{}{
			"v":    "2",
			"ps":   remark,
			"add":  host,
			"port": inbound.Port,
			"id":   uuid,
			"aid":  alterId,
			"net":  network,
			"type": "none",
			"host": wsHost,
			"path": wsPath,
			"tls":  security,
		}
		if network == "grpc" {
			obj["path"] = grpcServiceName
		}
		data, _ := json.Marshal(obj)
		return "vmess://" + base64.StdEncoding.EncodeToString(data)

	case "vless":
		clients, ok := settings["clients"].([]interface{})
		if !ok || len(clients) == 0 {
			return ""
		}
		client := clients[0].(map[string]interface{})
		uuid := client["id"].(string)
		flow := ""
		if f, ok := client["flow"].(string); ok {
			flow = f
		}

		params := fmt.Sprintf("type=%s&security=%s", network, security)
		if network == "ws" && wsPath != "" {
			params += "&path=" + wsPath
		}
		if network == "grpc" && grpcServiceName != "" {
			params += "&serviceName=" + grpcServiceName
		}
		if security == "tls" && sni != "" {
			params += "&sni=" + sni
		}
		if flow != "" {
			params += "&flow=" + flow
		}

		return fmt.Sprintf("vless://%s@%s:%d?%s#%s", uuid, host, inbound.Port, params, remark)

	case "trojan":
		clients, ok := settings["clients"].([]interface{})
		if !ok || len(clients) == 0 {
			return ""
		}
		client := clients[0].(map[string]interface{})
		password := client["password"].(string)

		params := ""
		if sni != "" {
			params = "?sni=" + sni
		}

		return fmt.Sprintf("trojan://%s@%s:%d%s#%s", password, host, inbound.Port, params, remark)

	case "shadowsocks":
		method, _ := settings["method"].(string)
		password, _ := settings["password"].(string)
		userinfo := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", method, password)))
		return fmt.Sprintf("ss://%s@%s:%d#%s", userinfo, host, inbound.Port, remark)
	}

	return ""
}
