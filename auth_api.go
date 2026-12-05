package main

import (
	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

func handleHealth(c *gin.Context) {
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": gin.H{"status": "healthy"}})
}

// ===== 认证 API =====

func handleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "请输入用户名和密码"})
		return
	}

	var user model.User
	if err := db.Where("username = ? AND password = ?", req.Username, req.Password).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"code": 1, "message": "用户名或密码错误"})
		return
	}

	if !user.Enable {
		c.JSON(403, gin.H{"code": 1, "message": "账户已禁用"})
		return
	}

	token := makeAuthToken(user.Username)

	c.JSON(200, gin.H{
		"code":    0,
		"message": "登录成功",
		"data": gin.H{
			"token": token,
			"user":  gin.H{"id": user.ID, "username": user.Username},
		},
	})
}

func handleMe(c *gin.Context) {
	username, _ := c.Get("username")
	name, _ := username.(string)
	var user model.User
	if name != "" {
		_ = db.Where("username = ?", name).First(&user).Error
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": gin.H{"id": user.ID, "username": name}})
}

// ===== 入站规则 API =====
