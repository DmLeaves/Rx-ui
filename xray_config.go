package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"rxui/internal/model"
)

// buildXrayConfigBytes 从数据库当前状态构建完整的 Xray 配置（JSON 字节）。
// 不落盘、不重载，供 generateXrayConfig 落盘与 applyXrayConfigSafely 预校验共用。
func buildXrayConfigBytes() ([]byte, error) {
	var inbounds []model.Inbound
	db.Where("enable = ?", true).Find(&inbounds)

	inboundConfigs := make([]map[string]interface{}, 0)
	for _, inbound := range inbounds {
		cfg := buildInboundConfig(&inbound)
		if cfg != nil {
			inboundConfigs = append(inboundConfigs, cfg)
		}
	}

	apiInbound := map[string]interface{}{
		"tag":      "api",
		"listen":   "127.0.0.1",
		"port":     10085,
		"protocol": "dokodemo-door",
		"settings": map[string]interface{}{
			"address": "127.0.0.1",
		},
	}
	inboundConfigs = append(inboundConfigs, apiInbound)

	// ===== 连锁代理：上游 outbound + 按客户端路由规则 =====
	// 基础 outbound
	outbounds := []map[string]interface{}{
		{"protocol": "freedom", "tag": "direct"},
		{"protocol": "blackhole", "tag": "blocked"},
		{"protocol": "freedom", "tag": "api"},
	}
	// 基础路由规则
	routingRules := []map[string]interface{}{
		{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"},
		{"type": "field", "outboundTag": "blocked", "ip": xrayPrivateRanges()},
	}

	// 找出所有「已启用且已绑定代理」的客户端
	var proxiedClients []model.Client
	db.Where("enable = ? AND proxy_id IS NOT NULL", true).Order("id asc").Find(&proxiedClients)
	if len(proxiedClients) > 0 {
		// 收集被引用的代理 ID
		neededProxyIDs := make(map[int]bool)
		for _, c := range proxiedClients {
			if c.ProxyID != nil {
				neededProxyIDs[*c.ProxyID] = true
			}
		}
		// 为每个有效（存在且启用）的代理生成一个 outbound
		validProxy := make(map[int]bool)
		for pid := range neededProxyIDs {
			var p model.ChainedProxy
			if err := db.First(&p, pid).Error; err != nil || !p.Enable {
				continue
			}
			ob := buildProxyOutbound(&p)
			if ob == nil {
				continue
			}
			outbounds = append(outbounds, ob)
			validProxy[p.ID] = true
		}
		// 为每个绑定了有效代理的客户端生成一条路由规则（按 user email 匹配）
		for _, c := range proxiedClients {
			if c.ProxyID == nil || !validProxy[*c.ProxyID] {
				continue
			}
			routingRules = append(routingRules, map[string]interface{}{
				"type":        "field",
				"user":        []string{fmt.Sprintf("clt-%d", c.ID)},
				"outboundTag": fmt.Sprintf("proxy-%d", *c.ProxyID),
			})
		}
	}

	config := map[string]interface{}{
		"log": map[string]interface{}{
			"loglevel": "warning",
		},
		"api": map[string]interface{}{
			"tag":      "api",
			"services": []string{"StatsService"},
		},
		"stats": map[string]interface{}{},
		"policy": map[string]interface{}{
			"levels": map[string]interface{}{
				"0": map[string]interface{}{
					"statsUserUplink":   true,
					"statsUserDownlink": true,
				},
			},
			"system": map[string]interface{}{
				"statsInboundUplink":   true,
				"statsInboundDownlink": true,
			},
		},
		"inbounds":  inboundConfigs,
		"outbounds": outbounds,
		"routing": map[string]interface{}{
			"rules": routingRules,
		},
	}

	return json.MarshalIndent(config, "", "  ")
}

// generateXrayConfig 从数据库生成配置并写入正式路径 ./data/xray.json（不做校验）。
func generateXrayConfig() error {
	data, err := buildXrayConfigBytes()
	if err != nil {
		return err
	}
	return os.WriteFile("./data/xray.json", data, 0644)
}

// applyXrayConfigSafely 安全地应用配置变更：先把候选配置写到临时文件并用 `xray -test`
// 校验，只有通过后才写入正式配置并重载 Xray。校验失败时返回错误，且**不触碰正在运行的
// Xray**（不会因一条错误的上游/入站配置导致全部用户掉线）。
//
// 与旧的 triggerXrayReloadAsync 不同：后者先 stop 再 start，无校验、无回滚、异步谎报成功。
func applyXrayConfigSafely(reason string) error {
	// Xray 未运行时仅落盘，下次启动时生效（无运行实例可切换/校验）
	if !xrayRunning.Load() {
		return generateXrayConfig()
	}

	data, err := buildXrayConfigBytes()
	if err != nil {
		return fmt.Errorf("生成配置失败: %w", err)
	}

	// 写候选文件并用真实 xray 校验
	candidate := "./data/xray.candidate.json"
	if err := os.WriteFile(candidate, data, 0644); err != nil {
		return fmt.Errorf("写入候选配置失败: %w", err)
	}
	defer os.Remove(candidate)

	testCmd := xrayCommand(context.Background(), getXrayBinPath(), "run", "-test", "-c", candidate)
	if out, err := testCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("配置校验失败，已保持原有运行配置不变: %s", strings.TrimSpace(string(out)))
	}

	// 校验通过：落盘正式配置并重载（startXray 会再次从库生成，与已校验内容一致）
	if err := os.WriteFile("./data/xray.json", data, 0644); err != nil {
		return fmt.Errorf("写入配置失败: %w", err)
	}
	if err := stopXray(); err != nil {
		return fmt.Errorf("停止 Xray 失败: %w", err)
	}
	time.Sleep(300 * time.Millisecond)
	if err := startXray(); err != nil {
		return fmt.Errorf("启动 Xray 失败: %w", err)
	}
	appendXrayEvent("INFO", "reload-safe", "配置已校验并重载: "+reason)
	return nil
}

// buildProxyOutbound 为一个上游代理生成 Xray outbound（tag = proxy-<id>）。
//
//   - 复杂协议（vless/vmess/trojan/shadowsocks）：注入存库的原始 settings/streamSettings。
//   - 简单协议（socks/http）：按 Host/Port/Username/Password 构建 servers（向后兼容旧数据）。
//
// 返回 nil 表示该记录数据不完整、应跳过。
func buildProxyOutbound(p *model.ChainedProxy) map[string]interface{} {
	tag := fmt.Sprintf("proxy-%d", p.ID)

	if strings.TrimSpace(p.Settings) != "" {
		var settings map[string]interface{}
		if err := json.Unmarshal([]byte(p.Settings), &settings); err != nil {
			log.Printf("警告: proxy-%d settings JSON 非法，已跳过: %v", p.ID, err)
			return nil
		}
		ob := map[string]interface{}{
			"tag":      tag,
			"protocol": p.Protocol,
			"settings": settings,
		}
		if strings.TrimSpace(p.StreamSettings) != "" {
			var stream map[string]interface{}
			if err := json.Unmarshal([]byte(p.StreamSettings), &stream); err != nil {
				log.Printf("警告: proxy-%d streamSettings JSON 非法，已跳过: %v", p.ID, err)
				return nil
			}
			ob["streamSettings"] = stream
		}
		return ob
	}

	// 简单代理：socks / http
	server := map[string]interface{}{"address": p.Host, "port": p.Port}
	if strings.TrimSpace(p.Username) != "" {
		server["users"] = []map[string]interface{}{
			{"user": p.Username, "pass": p.Password},
		}
	}
	return map[string]interface{}{
		"tag":      tag,
		"protocol": p.Protocol, // socks | http
		"settings": map[string]interface{}{
			"servers": []map[string]interface{}{server},
		},
	}
}

func buildInboundConfig(inbound *model.Inbound) map[string]interface{} {
	var settings map[string]interface{}
	json.Unmarshal([]byte(inbound.Settings), &settings)

	var streamSettings map[string]interface{}
	if inbound.StreamSettings != "" {
		json.Unmarshal([]byte(inbound.StreamSettings), &streamSettings)
	}

	var sniffing map[string]interface{}
	if inbound.Sniffing != "" {
		json.Unmarshal([]byte(inbound.Sniffing), &sniffing)
	}

	cfg := map[string]interface{}{
		"tag":      inbound.Tag,
		"port":     inbound.Port,
		"protocol": inbound.Protocol,
		"settings": settings,
	}

	if inbound.Listen != "" {
		cfg["listen"] = inbound.Listen
	}

	if streamSettings != nil {
		cfg["streamSettings"] = streamSettings
	}

	if sniffing != nil {
		cfg["sniffing"] = sniffing
	}

	return cfg
}

// ===== 系统状态 API =====
