package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"rxui/internal/model"

	"gorm.io/gorm"
)

type TrafficStats struct {
	Tag      string `json:"tag"`
	Uplink   int64  `json:"uplink"`
	Downlink int64  `json:"downlink"`
}

var (
	trafficMu           sync.Mutex
	lastInboundUplink   = map[string]int64{}
	lastInboundDownlink = map[string]int64{}
	lastClientUplink    = map[int]int64{}
	lastClientDownlink  = map[int]int64{}
)

// getXrayStats 获取 Xray 入站流量统计（通过 Xray API）
func getXrayStats(ctx context.Context) ([]TrafficStats, error) {
	if !xrayRunning.Load() {
		return []TrafficStats{}, nil
	}

	values, err := queryXrayStats(ctx, "inbound>>>")
	if err != nil {
		return nil, err
	}
	return inboundTraffic(values), nil
}

func inboundTraffic(values []*xrayStat) []TrafficStats {
	statsMap := map[string]TrafficStats{}

	for _, stat := range values {
		// inbound>>>tag>>>traffic>>>uplink/downlink
		if !strings.HasPrefix(stat.Name, "inbound>>>") {
			continue
		}
		tag, direction, ok := strings.Cut(strings.TrimPrefix(stat.Name, "inbound>>>"), ">>>traffic>>>")
		if !ok || tag == "api" {
			continue
		}
		traffic := statsMap[tag]
		traffic.Tag = tag
		switch direction {
		case "uplink":
			traffic.Uplink = stat.Value
		case "downlink":
			traffic.Downlink = stat.Value
		default:
			continue
		}
		statsMap[tag] = traffic
	}

	res := make([]TrafficStats, 0, len(statsMap))
	for _, s := range statsMap {
		res = append(res, s)
	}
	return res
}

// getInboundTraffic 获取单个入站的流量
func getInboundTraffic(ctx context.Context, tag string) (uplink, downlink int64, err error) {
	stats, err := getXrayStats(ctx)
	if err != nil {
		return 0, 0, err
	}
	for _, s := range stats {
		if s.Tag == tag {
			return s.Uplink, s.Downlink, nil
		}
	}
	return 0, 0, nil
}

// syncTrafficToDatabase 同步流量到数据库（累计增量）
func syncTrafficToDatabase() error {
	values, err := queryXrayStats(context.Background(), "")
	if err != nil {
		return err
	}

	trafficMu.Lock()
	defer trafficMu.Unlock()

	for _, s := range inboundTraffic(values) {
		prevUp, hasPrevUp := lastInboundUplink[s.Tag]
		prevDown, hasPrevDown := lastInboundDownlink[s.Tag]

		deltaUp := int64(0)
		deltaDown := int64(0)
		if hasPrevUp {
			deltaUp = s.Uplink - prevUp
			if deltaUp < 0 {
				// Xray 重启后计数器归零，当前值作为新的增量
				deltaUp = s.Uplink
			}
		}
		if hasPrevDown {
			deltaDown = s.Downlink - prevDown
			if deltaDown < 0 {
				deltaDown = s.Downlink
			}
		}

		lastInboundUplink[s.Tag] = s.Uplink
		lastInboundDownlink[s.Tag] = s.Downlink

		if hasPrevUp || hasPrevDown {
			if deltaUp > 0 || deltaDown > 0 {
				db.Model(&model.Inbound{}).Where("tag = ?", s.Tag).Updates(map[string]interface{}{
					"up":   gorm.Expr("up + ?", deltaUp),
					"down": gorm.Expr("down + ?", deltaDown),
				})
			}
		}
	}

	// 客户端流量（需要客户端在 settings 里带 email=clt-<id>）
	for _, stat := range values {
		// user>>>clt-123>>>traffic>>>uplink/downlink
		if !strings.HasPrefix(stat.Name, "user>>>clt-") {
			continue
		}
		clientID, dir, ok := strings.Cut(strings.TrimPrefix(stat.Name, "user>>>clt-"), ">>>traffic>>>")
		if !ok {
			continue
		}
		id, convErr := strconv.Atoi(clientID)
		if convErr != nil {
			continue
		}
		v := stat.Value

		if dir == "uplink" {
			prev, hasPrev := lastClientUplink[id]
			delta := int64(0)
			if hasPrev {
				delta = v - prev
				if delta < 0 {
					delta = v
				}
			}
			lastClientUplink[id] = v
			if hasPrev && delta > 0 {
				db.Model(&model.Client{}).Where("id = ?", id).Update("up", gorm.Expr("up + ?", delta))
			}
		} else if dir == "downlink" {
			prev, hasPrev := lastClientDownlink[id]
			delta := int64(0)
			if hasPrev {
				delta = v - prev
				if delta < 0 {
					delta = v
				}
			}
			lastClientDownlink[id] = v
			if hasPrev && delta > 0 {
				db.Model(&model.Client{}).Where("id = ?", id).Update("down", gorm.Expr("down + ?", delta))
			}
		}
	}

	return nil
}

// startTrafficSyncJob 启动流量同步定时任务
func startTrafficSyncJob() {
	ticker := time.NewTicker(15 * time.Second)
	go func() {
		for range ticker.C {
			if xrayRunning.Load() {
				_ = syncTrafficToDatabase()
			}
		}
	}()
}

// formatTraffic 格式化流量显示
func formatTraffic(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/TB)
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
