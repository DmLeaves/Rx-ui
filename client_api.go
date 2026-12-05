package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

func handleGetClients(c *gin.Context) {
	inboundId := c.Query("inboundId")
	var clients []model.Client
	if inboundId != "" {
		db.Where("inbound_id = ?", inboundId).Find(&clients)
	} else {
		db.Find(&clients)
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": clients})
}

func rebuildInboundClientSettings(inboundID int) error {
	var inbound model.Inbound
	if err := db.First(&inbound, inboundID).Error; err != nil {
		return err
	}

	var settings map[string]interface{}
	if strings.TrimSpace(inbound.Settings) != "" {
		_ = json.Unmarshal([]byte(inbound.Settings), &settings)
	}
	if settings == nil {
		settings = map[string]interface{}{}
	}

	var clients []model.Client
	db.Where("inbound_id = ? AND enable = ?", inboundID, true).Order("id asc").Find(&clients)

	switch inbound.Protocol {
	case model.ProtocolVMess:
		arr := make([]map[string]interface{}, 0)
		for _, c := range clients {
			if strings.TrimSpace(c.UUID) == "" {
				continue
			}
			arr = append(arr, map[string]interface{}{"id": c.UUID, "alterId": 0, "email": fmt.Sprintf("clt-%d", c.ID)})
		}
		settings["clients"] = arr
	case model.ProtocolVLESS:
		arr := make([]map[string]interface{}, 0)
		for _, c := range clients {
			if strings.TrimSpace(c.UUID) == "" {
				continue
			}
			arr = append(arr, map[string]interface{}{"id": c.UUID, "flow": c.Flow, "email": fmt.Sprintf("clt-%d", c.ID)})
		}
		settings["clients"] = arr
		if _, ok := settings["decryption"]; !ok {
			settings["decryption"] = "none"
		}
	case model.ProtocolTrojan:
		arr := make([]map[string]interface{}, 0)
		for _, c := range clients {
			if strings.TrimSpace(c.Password) == "" {
				continue
			}
			arr = append(arr, map[string]interface{}{"password": c.Password, "email": fmt.Sprintf("clt-%d", c.ID)})
		}
		settings["clients"] = arr
	case model.ProtocolShadowsocks:
		for _, c := range clients {
			if strings.TrimSpace(c.Password) != "" {
				settings["password"] = c.Password
				break
			}
		}
	}

	b, _ := json.Marshal(settings)
	inbound.Settings = string(b)
	return db.Save(&inbound).Error
}

// syncInboundClientsToSettings 从 clients 表重建入站客户端设置，并在运行时异步重载 Xray。
func syncInboundClientsToSettings(inboundID int) error {
	if err := rebuildInboundClientSettings(inboundID); err != nil {
		return err
	}
	if xrayRunning.Load() {
		triggerXrayReloadAsync(fmt.Sprintf("clients-updated inbound=%d", inboundID))
	}
	return nil
}

// migrateSettingsClientsToTable 将「仅存在于入站 settings、而 clients 表中没有」的客户端迁移进表。
// 这样「入站页保存」提交的内联 clients 不会覆盖掉「客户端页」加的人——clients 表为唯一来源。
func migrateSettingsClientsToTable(inboundID int) error {
	var inbound model.Inbound
	if err := db.First(&inbound, inboundID).Error; err != nil {
		return err
	}
	var settings map[string]interface{}
	if strings.TrimSpace(inbound.Settings) != "" {
		_ = json.Unmarshal([]byte(inbound.Settings), &settings)
	}
	arr, _ := settings["clients"].([]interface{})
	for _, it := range arr {
		m, ok := it.(map[string]interface{})
		if !ok {
			continue
		}
		uuid := strings.TrimSpace(strFromAny(m["id"]))
		pwd := strings.TrimSpace(strFromAny(m["password"]))
		flow := strFromAny(m["flow"])
		q := db.Model(&model.Client{}).Where("inbound_id = ?", inboundID)
		switch inbound.Protocol {
		case model.ProtocolVMess, model.ProtocolVLESS:
			if uuid == "" {
				continue
			}
			q = q.Where("uuid = ?", uuid)
		case model.ProtocolTrojan:
			if pwd == "" {
				continue
			}
			q = q.Where("password = ?", pwd)
		default:
			continue // shadowsocks 等用单密码，由 rebuild 单独处理，无需迁移
		}
		var count int64
		if err := q.Count(&count).Error; err != nil || count > 0 {
			continue
		}
		remark := strings.TrimSpace(strFromAny(m["email"]))
		if remark == "" {
			remark = "migrated"
		}
		_ = db.Create(&model.Client{InboundID: inboundID, UUID: uuid, Password: pwd, Flow: flow, Enable: true, Remark: remark, SubToken: randHexToken()}).Error
	}
	return nil
}

// reconcileInboundClients 先迁移 settings 内联客户端进表，再用表重建 settings.clients。
// 不触发重载（由调用方的 applyInboundRuntimeChanges 统一应用）。
func reconcileInboundClients(inboundID int) error {
	if err := migrateSettingsClientsToTable(inboundID); err != nil {
		return err
	}
	return rebuildInboundClientSettings(inboundID)
}

func validateClientUnique(client *model.Client, excludeID int) error {
	var inbound model.Inbound
	if err := db.First(&inbound, client.InboundID).Error; err != nil {
		return fmt.Errorf("入站规则不存在")
	}

	q := db.Model(&model.Client{}).Where("inbound_id = ?", client.InboundID)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}

	switch inbound.Protocol {
	case model.ProtocolVMess, model.ProtocolVLESS:
		uuid := strings.TrimSpace(client.UUID)
		if uuid == "" {
			return fmt.Errorf("UUID 不能为空")
		}
		var count int64
		if err := q.Where("uuid = ?", uuid).Count(&count).Error; err != nil {
			return fmt.Errorf("校验失败: %v", err)
		}
		if count > 0 {
			return fmt.Errorf("该 UUID 已存在于当前入站")
		}
	case model.ProtocolTrojan, model.ProtocolShadowsocks:
		pwd := strings.TrimSpace(client.Password)
		if pwd == "" {
			return fmt.Errorf("密码不能为空")
		}
		var count int64
		if err := q.Where("password = ?", pwd).Count(&count).Error; err != nil {
			return fmt.Errorf("校验失败: %v", err)
		}
		if count > 0 {
			return fmt.Errorf("该密码已存在于当前入站")
		}
	}

	return nil
}

func handleCreateClient(c *gin.Context) {
	var client model.Client
	if err := c.ShouldBindJSON(&client); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	if client.InboundID == 0 {
		c.JSON(400, gin.H{"code": 1, "message": "inboundId 不能为空"})
		return
	}
	if err := validateClientUnique(&client, 0); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": err.Error()})
		return
	}
	if strings.TrimSpace(client.SubToken) == "" {
		client.SubToken = randHexToken()
	}
	if err := db.Create(&client).Error; err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "创建失败"})
		return
	}
	_ = syncInboundClientsToSettings(client.InboundID)
	c.JSON(201, gin.H{"code": 0, "message": "创建成功", "data": client})
}

func handleUpdateClient(c *gin.Context) {
	id := c.Param("id")
	var client model.Client
	if err := db.First(&client, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "客户端不存在"})
		return
	}
	inboundID := client.InboundID
	clientID := client.ID
	if err := c.ShouldBindJSON(&client); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	client.ID = clientID
	client.InboundID = inboundID
	if err := validateClientUnique(&client, clientID); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": err.Error()})
		return
	}
	if err := db.Save(&client).Error; err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "更新失败"})
		return
	}
	_ = syncInboundClientsToSettings(client.InboundID)
	c.JSON(200, gin.H{"code": 0, "message": "更新成功", "data": client})
}

func handleDeleteClient(c *gin.Context) {
	id := c.Param("id")
	var client model.Client
	if err := db.First(&client, id).Error; err != nil {
		c.JSON(200, gin.H{"code": 0, "message": "客户端不存在，视为已删除"})
		return
	}
	if err := db.Delete(&model.Client{}, id).Error; err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "删除失败"})
		return
	}
	_ = syncInboundClientsToSettings(client.InboundID)
	c.JSON(200, gin.H{"code": 0, "message": "删除成功"})
}

// ===== 连锁代理（上游代理链）API =====
