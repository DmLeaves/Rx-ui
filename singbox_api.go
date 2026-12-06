package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"rxui/internal/model"
)

func singBoxStatus() (gin.H, error) {
	nodes, err := listSingBoxNodes()
	return gin.H{"running": isSingBoxRunning(), "nodes": nodes, "realityServerName": singBoxRealitySNI}, err
}

func singBoxErrorStatus(err error) int {
	switch {
	case errors.Is(err, errSingBoxInput):
		return http.StatusBadRequest
	case errors.Is(err, gorm.ErrRecordNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func handleSingBoxList(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	result, err := singBoxStatus()
	if err != nil {
		c.JSON(500, gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": result})
}

func handleSingBoxDeploy(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var req singBoxDeployRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "部署参数无效: " + err.Error()})
		return
	}
	result, err := deploySingBox(req)
	if err != nil {
		c.JSON(singBoxErrorStatus(err), gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(201, gin.H{"code": 0, "message": "节点已启动", "data": result})
}

func handleSingBoxDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := deleteSingBoxNode(id); err != nil {
		c.JSON(singBoxErrorStatus(err), gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "节点已删除"})
}

var errSingBoxCertInUse = errors.New("证书正在被 sing-box 节点使用")

func deleteCertificateRecord(id int) error {
	singBox.Lock()
	defer singBox.Unlock()
	var count int64
	if err := db.Model(&model.SingBoxNode{}).Where("certificate_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errSingBoxCertInUse
	}
	return db.Delete(&model.Certificate{}, id).Error
}
