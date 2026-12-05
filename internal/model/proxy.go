package model

import "time"

// ChainedProxy 连锁（上游）代理
// 每条记录对应一个上游代理服务器，可被客户端选择以实现「代理链」转发。
// 在 Xray 中会生成一个 outbound（tag = proxy-<id>），
// 被分配该代理的客户端流量经路由规则导向此 outbound。
//
// 支持两类上游：
//   - 简单代理（socks / http）：仅用 Host/Port/Username/Password，Settings 为空，
//     生成 outbound 时按老逻辑构建 servers。
//   - 复杂代理（vless / vmess / trojan / shadowsocks）：由分享链接或原始 JSON 解析而来，
//     完整的 outbound.settings / streamSettings 存于 Settings / StreamSettings（原始 Xray JSON），
//     生成 outbound 时直接注入。Host/Port 仅用于列表展示。
type ChainedProxy struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Remark   string `json:"remark" gorm:"size:128"`                // 备注名称
	Protocol string `json:"protocol" gorm:"size:16;default:socks"` // 上游协议：socks | http | vless | vmess | trojan | shadowsocks
	Host     string `json:"host" gorm:"size:256"`                  // 主机地址（复杂代理仅用于展示）
	Port     int    `json:"port"`                                  // 端口（复杂代理仅用于展示）
	Username string `json:"username" gorm:"size:256"`              // 认证用户名（socks/http 可选）
	Password string `json:"password" gorm:"size:256"`              // 认证密码（socks/http 可选）
	Enable   bool   `json:"enable" gorm:"default:true"`            // 是否启用

	// Settings 复杂代理的 outbound.settings 原始 JSON（vnext/servers 等）。为空表示走老的 socks/http 构建逻辑。
	Settings string `json:"settings" gorm:"type:text"`
	// StreamSettings 复杂代理的 outbound.streamSettings 原始 JSON（tls/reality/ws/grpc/tcp 等）。可为空。
	StreamSettings string `json:"streamSettings" gorm:"type:text"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (ChainedProxy) TableName() string {
	return "chained_proxies"
}
