package main

import (
	"runtime"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/load"
	"github.com/shirou/gopsutil/mem"

	"rxui/internal/model"
)

var cpuSample struct {
	sync.Mutex
	updated time.Time
	percent float64
}

func getCPUUsage() float64 {
	cpuSample.Lock()
	defer cpuSample.Unlock()
	if time.Since(cpuSample.updated) >= time.Second {
		if values, err := cpu.Percent(0, false); err == nil && len(values) > 0 {
			cpuSample.percent = values[0]
			cpuSample.updated = time.Now()
		}
	}
	return cpuSample.percent
}

func handleSystemStatus(c *gin.Context) {
	// 内存信息
	memInfo, _ := mem.VirtualMemory()
	memTotal := uint64(0)
	memUsed := uint64(0)
	if memInfo != nil {
		memTotal = memInfo.Total
		memUsed = memInfo.Used
	}

	// 负载信息
	loadInfo, _ := load.Avg()
	loadAvg := []float64{0, 0, 0}
	if loadInfo != nil {
		loadAvg = []float64{loadInfo.Load1, loadInfo.Load5, loadInfo.Load15}
	}

	// 主机信息
	uptime, _ := host.Uptime()

	// 入站规则流量统计
	var totalUp, totalDown, inboundCount int64
	_ = db.WithContext(c.Request.Context()).Model(&model.Inbound{}).
		Select("COALESCE(SUM(up), 0), COALESCE(SUM(down), 0), COUNT(*)").
		Row().Scan(&totalUp, &totalDown, &inboundCount)

	c.JSON(200, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"cpu": gin.H{
				"cores":   runtime.NumCPU(),
				"percent": getCPUUsage(),
			},
			"memory": gin.H{
				"total": memTotal,
				"used":  memUsed,
			},
			"load":   loadAvg,
			"uptime": uptime,
			"traffic": gin.H{
				"up":   totalUp,
				"down": totalDown,
			},
			"xray": gin.H{
				"running":  xrayRunning.Load(),
				"desired":  xrayDesiredRunning.Load(),
				"disabled": isXrayDisabled(),
				"version":  getXrayVersion(),
			},
			"singBox":      gin.H{"running": isSingBoxRunning()},
			"panelUptime":  int64(time.Since(startTime).Seconds()),
			"inboundCount": inboundCount,
		},
	})
}

// ===== 流量统计 API =====

func handleGetTraffic(c *gin.Context) {
	stats, err := getXrayStats(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "获取流量统计失败: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": stats})
}

func handleGetTrafficByTag(c *gin.Context) {
	tag := c.Param("tag")
	uplink, downlink, err := getInboundTraffic(c.Request.Context(), tag)
	if err != nil {
		c.JSON(500, gin.H{"code": 1, "message": "获取流量失败: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"tag":      tag,
			"uplink":   uplink,
			"downlink": downlink,
		},
	})
}

// ===== 订阅 API =====
