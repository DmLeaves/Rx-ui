package main

import (
	"sync"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

var defaultSettings = map[string]string{
	"webPort":         "54321",
	"webBasePath":     "/",
	"panelAddress":    "", // 面板对外地址(如 https://panel.example.com)，留空则按请求自动推断
	"webCertFile":     "",
	"webKeyFile":      "",
	"xrayBinPath":     "", // 自动检测
	"timeZone":        "Asia/Shanghai",
	"acmeEmail":       "",
	"acmeDnsProvider": "cloudflare",
	"acmeDnsApiToken": "",
	"acmeEnabled":     "false",
	"controlClients":  "{}",
}

var (
	settingsMu sync.RWMutex
	settings   = map[string]string{} // 全局配置：务必经下列访问器读写以保证并发安全
)

// getSetting 并发安全地读取一个配置项
func getSetting(key string) string {
	settingsMu.RLock()
	defer settingsMu.RUnlock()
	return settings[key]
}

// setSettingMem 仅更新内存（不持久化）
func setSettingMem(key, value string) {
	settingsMu.Lock()
	settings[key] = value
	settingsMu.Unlock()
}

// setSetting 更新内存并持久化到 DB
func setSetting(key, value string) {
	setSettingMem(key, value)
	upsertSetting(key, value)
}

// snapshotSettings 返回配置的并发安全拷贝
func snapshotSettings() map[string]string {
	settingsMu.RLock()
	defer settingsMu.RUnlock()
	out := make(map[string]string, len(settings))
	for k, v := range settings {
		out[k] = v
	}
	return out
}

func loadSettingsFromDB() {
	var rows []model.Setting
	db.Find(&rows)

	settingsMu.Lock()
	for k, v := range defaultSettings {
		settings[k] = v
	}
	for _, row := range rows {
		settings[row.Key] = row.Value
	}
	for k, v := range defaultSettings {
		if cur, ok := settings[k]; !ok || cur == "" {
			settings[k] = v
		}
	}
	persist := make(map[string]string, len(defaultSettings))
	for k := range defaultSettings {
		persist[k] = settings[k]
	}
	settingsMu.Unlock()

	for k, v := range persist {
		upsertSetting(k, v)
	}
}

func upsertSetting(key, value string) {
	var s model.Setting
	db.Where("key = ?", key).Assign(model.Setting{Value: value}).FirstOrCreate(&s, model.Setting{Key: key})
}

// getXrayBinPath 获取 Xray 二进制路径
func getXrayBinPath() string {
	if p := getSetting("xrayBinPath"); p != "" {
		return p
	}
	return getXrayPath()
}

func handleGetSettings(c *gin.Context) {
	// 不向前端返回敏感项：authSecret(可伪造登录令牌) / controlClients(AI 客户端公钥库)
	safe := snapshotSettings()
	delete(safe, "authSecret")
	delete(safe, "controlClients")
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": safe})
}

func handleUpdateSettings(c *gin.Context) {
	var newSettings map[string]string
	if err := c.ShouldBindJSON(&newSettings); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	for k, v := range newSettings {
		setSetting(k, v)
	}
	go reconcileFirewall()
	c.JSON(200, gin.H{"code": 0, "message": "设置已更新"})
}

// ===== 防火墙管理 API =====
