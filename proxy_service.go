package main

import (
	"errors"
	"fmt"

	"rxui/internal/model"
)

// 上游代理 / 客户端出口绑定的领域逻辑。
// REST 处理器（main.go）与 AI 控制端（control_api.go）共用这里的函数，
// 确保「校验后应用 + 失败回滚」的安全语义只有一处实现，避免一处改动、另一处遗漏。

// 供调用方区分错误类型以返回合适的状态码/错误码。
var (
	errProxyNotFound  = errors.New("代理不存在")
	errClientNotFound = errors.New("客户端不存在")
)

// createProxy 依据请求创建上游代理。
// 新建的代理尚未被任何客户端引用，不会进入运行配置，故此处不触发 Xray 重载。
func createProxy(req *proxyUpsertRequest) (*model.ChainedProxy, error) {
	proxy := model.ChainedProxy{Enable: true}
	if err := req.applyTo(&proxy); err != nil {
		return nil, err
	}
	if err := db.Create(&proxy).Error; err != nil {
		return nil, fmt.Errorf("创建失败: %w", err)
	}
	return &proxy, nil
}

// updateProxy 更新上游代理并安全应用配置；若新配置校验失败则回滚数据、不影响运行中的 Xray。
func updateProxy(id int, req *proxyUpsertRequest) (*model.ChainedProxy, error) {
	var proxy model.ChainedProxy
	if err := db.First(&proxy, id).Error; err != nil {
		return nil, errProxyNotFound
	}
	old := proxy // 校验失败时回滚
	if err := req.applyTo(&proxy); err != nil {
		return nil, err
	}
	if err := db.Save(&proxy).Error; err != nil {
		return nil, fmt.Errorf("更新失败: %w", err)
	}
	if err := applyXrayConfigSafely(fmt.Sprintf("proxy-updated id=%d", proxy.ID)); err != nil {
		db.Save(&old)
		return nil, fmt.Errorf("更新已回滚: %w", err)
	}
	return &proxy, nil
}

// deleteProxy 删除上游代理，并解除所有引用它的客户端绑定（恢复直连），随后安全应用配置。
// 删除只会移除 outbound 与路由，不会使配置非法。
func deleteProxy(id int) error {
	db.Model(&model.Client{}).Where("proxy_id = ?", id).Update("proxy_id", nil)
	if err := db.Delete(&model.ChainedProxy{}, id).Error; err != nil {
		return fmt.Errorf("删除失败: %w", err)
	}
	return applyXrayConfigSafely(fmt.Sprintf("proxy-deleted id=%d", id))
}

// setClientProxy 设置或清除某客户端的出口代理（proxyID 为 nil 表示恢复直连），并安全应用配置；
// 若目标代理配置非法导致校验失败，则回滚绑定、不影响运行中的 Xray。
func setClientProxy(clientID int, proxyID *int) error {
	var client model.Client
	if err := db.First(&client, clientID).Error; err != nil {
		return errClientNotFound
	}
	if proxyID != nil {
		var proxy model.ChainedProxy
		if err := db.First(&proxy, *proxyID).Error; err != nil {
			return errProxyNotFound
		}
	}
	oldProxyID := client.ProxyID // 回滚用
	if err := db.Model(&client).Update("proxy_id", proxyID).Error; err != nil {
		return fmt.Errorf("设置失败: %w", err)
	}
	if err := applyXrayConfigSafely(fmt.Sprintf("client-proxy-updated client=%d", clientID)); err != nil {
		db.Model(&client).Update("proxy_id", oldProxyID)
		return fmt.Errorf("设置已回滚: %w", err)
	}
	return nil
}
