package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"rxui/internal/model"
)

func handleGetUsers(c *gin.Context) {
	var users []model.User
	db.Find(&users)
	result := make([]gin.H, len(users))
	for i, u := range users {
		result[i] = gin.H{"id": u.ID, "username": u.Username, "enable": u.Enable, "createdAt": u.CreatedAt}
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": result})
}

func handleCreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "请输入用户名和密码（密码至少6位）"})
		return
	}
	var existing model.User
	if db.Where("username = ?", req.Username).First(&existing).Error == nil {
		c.JSON(400, gin.H{"code": 1, "message": "用户名已存在"})
		return
	}
	user := model.User{Username: req.Username, Password: req.Password, Enable: true}
	db.Create(&user)
	c.JSON(201, gin.H{"code": 0, "message": "用户已创建"})
}

func handleChangePassword(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		NewPassword string `json:"newPassword" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "密码至少6位"})
		return
	}
	var user model.User
	if err := db.First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "用户不存在"})
		return
	}
	accountDB := db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Silent)})
	if err := accountDB.Model(&user).Update("password", req.NewPassword).Error; err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "保存密码失败"})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "密码已更新并生效"})
}

func handleDeleteUser(c *gin.Context) {
	id := c.Param("id")
	db.Delete(&model.User{}, id)
	c.JSON(200, gin.H{"code": 0, "message": "用户已删除"})
}

// ===== 证书管理 API =====
