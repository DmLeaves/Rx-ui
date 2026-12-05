package main

import (
	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

func handleListFirewallRules(c *gin.Context) {
	var rules []model.FirewallRule
	db.Order("id desc").Find(&rules)
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": rules})
}

func handleCreateFirewallRule(c *gin.Context) {
	var req model.FirewallRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	req.Scope = model.FirewallScopeCustom
	if req.Protocol == "" {
		req.Protocol = "tcp"
	}
	if req.Source == "" {
		req.Source = "any"
	}
	if req.Action == "" {
		req.Action = "allow"
	}
	req.Status = model.FirewallStatusPending
	db.Create(&req)
	applied, removed, err := reconcileFirewall()
	if err != nil {
		c.JSON(200, gin.H{"code": 0, "message": "已创建，防火墙同步存在告警", "data": gin.H{"rule": req, "applied": applied, "removed": removed, "error": err.Error()}})
		return
	}
	c.JSON(201, gin.H{"code": 0, "message": "创建成功", "data": req})
}

func handleUpdateFirewallRule(c *gin.Context) {
	id := c.Param("id")
	var existing model.FirewallRule
	if err := db.First(&existing, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "规则不存在"})
		return
	}
	var req model.FirewallRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	existing.Port = req.Port
	existing.Protocol = req.Protocol
	existing.Source = req.Source
	existing.Action = req.Action
	existing.Status = model.FirewallStatusPending
	db.Save(&existing)
	reconcileFirewall()
	c.JSON(200, gin.H{"code": 0, "message": "更新成功", "data": existing})
}

func handleDeleteFirewallRule(c *gin.Context) {
	id := c.Param("id")
	var existing model.FirewallRule
	if err := db.First(&existing, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "规则不存在"})
		return
	}
	db.Delete(&existing)
	reconcileFirewall()
	c.JSON(200, gin.H{"code": 0, "message": "删除成功"})
}

func handleReconcileFirewall(c *gin.Context) {
	applied, removed, err := reconcileFirewall()
	if err != nil {
		c.JSON(200, gin.H{"code": 0, "message": "同步完成（有告警）", "data": gin.H{"applied": applied, "removed": removed, "error": err.Error(), "provider": detectFirewallProvider()}})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "同步完成", "data": gin.H{"applied": applied, "removed": removed, "provider": detectFirewallProvider()}})
}

// ===== Xray 控制 API =====
