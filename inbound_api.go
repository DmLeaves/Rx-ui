package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

func handleGetInbounds(c *gin.Context) {
	var inbounds []model.Inbound
	db.Find(&inbounds)
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": inbounds})
}

func handleCreateInbound(c *gin.Context) {
	var inbound model.Inbound
	if err := c.ShouldBindJSON(&inbound); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误: " + err.Error()})
		return
	}
	if inbound.Tag == "" {
		inbound.Tag = fmt.Sprintf("inbound-%d", inbound.Port)
	}
	proxyPortMu.Lock()
	defer proxyPortMu.Unlock()
	if err := checkSingBoxPort(inbound.Port, "tcp"); err != nil {
		c.JSON(409, gin.H{"code": 1, "message": err.Error()})
		return
	}
	if err := db.Create(&inbound).Error; err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "创建失败: " + err.Error()})
		return
	}
	_ = reconcileInboundClients(inbound.ID) // 内联 clients 迁移进表并以表为准重建
	if err := applyInboundRuntimeChanges(); err != nil {
		_ = db.Delete(&model.Inbound{}, inbound.ID).Error
		c.JSON(500, gin.H{"code": 1, "message": "入站已回滚，Xray 应用失败: " + err.Error()})
		return
	}
	go reconcileFirewall()
	msg := "创建成功"
	if xrayRunning.Load() {
		msg = "创建成功，已应用到 Xray"
	}
	c.JSON(201, gin.H{"code": 0, "message": msg, "data": inbound})
}

func handleUpdateInbound(c *gin.Context) {
	id := c.Param("id")
	var oldInbound model.Inbound
	if err := db.First(&oldInbound, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "入站规则不存在"})
		return
	}
	inbound := oldInbound
	if err := c.ShouldBindJSON(&inbound); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	inbound.ID = oldInbound.ID
	proxyPortMu.Lock()
	defer proxyPortMu.Unlock()
	if err := checkSingBoxPort(inbound.Port, "tcp"); err != nil {
		c.JSON(409, gin.H{"code": 1, "message": err.Error()})
		return
	}
	if err := db.Save(&inbound).Error; err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "更新失败: " + err.Error()})
		return
	}
	_ = reconcileInboundClients(inbound.ID) // 不让入站表单的 clients 覆盖客户端页加的人
	if err := applyInboundRuntimeChanges(); err != nil {
		_ = db.Save(&oldInbound).Error
		c.JSON(500, gin.H{"code": 1, "message": "更新已回滚，Xray 应用失败: " + err.Error()})
		return
	}
	go reconcileFirewall()
	msg := "更新成功"
	if xrayRunning.Load() {
		msg = "更新成功，已应用到 Xray"
	}
	c.JSON(200, gin.H{"code": 0, "message": msg, "data": inbound})
}

func applyInboundRuntimeChanges() error {
	if !xrayRunning.Load() {
		return nil
	}
	if err := generateXrayConfig(); err != nil {
		return fmt.Errorf("生成配置失败: %w", err)
	}
	xrayBin := getXrayBinPath()
	testCmd := xrayCommand(context.Background(), xrayBin, "run", "-test", "-c", "./data/xray.json")
	if out, err := testCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("配置校验失败: %v, 输出: %s", err, strings.TrimSpace(string(out)))
	}
	if err := stopXray(); err != nil {
		return fmt.Errorf("停止 Xray 失败: %w", err)
	}
	time.Sleep(300 * time.Millisecond)
	if err := startXray(); err != nil {
		return fmt.Errorf("启动 Xray 失败: %w", err)
	}
	return nil
}

func handleDeleteInbound(c *gin.Context) {
	id := c.Param("id")
	// 删除关联的客户端
	db.Where("inbound_id = ?", id).Delete(&model.Client{})
	db.Delete(&model.Inbound{}, id)
	go reconcileFirewall()
	c.JSON(200, gin.H{"code": 0, "message": "删除成功"})
}

func handleResetInboundTraffic(c *gin.Context) {
	id := c.Param("id")
	db.Model(&model.Inbound{}).Where("id = ?", id).Updates(map[string]interface{}{"up": 0, "down": 0})
	c.JSON(200, gin.H{"code": 0, "message": "流量已重置"})
}

// ===== 客户端 API =====
