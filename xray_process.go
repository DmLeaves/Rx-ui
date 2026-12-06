package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type XrayEvent struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

var xrayVersionCache struct {
	sync.Mutex
	path       string
	info       os.FileInfo
	version    string
	retryAfter time.Time
}

func xrayCommand(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	if limit := strings.TrimSpace(os.Getenv("RXUI_XRAY_GOMEMLIMIT")); limit != "" {
		cmd.Env = append(cmd.Environ(), "GOMEMLIMIT="+limit)
	}
	return cmd
}

func getXrayVersion() string {
	if isXrayDisabled() {
		return ""
	}
	const unavailable = "未安装"
	path := getXrayBinPath()
	info, err := os.Stat(path)
	if err != nil {
		return unavailable
	}

	xrayVersionCache.Lock()
	defer xrayVersionCache.Unlock()
	previous := xrayVersionCache.info
	if previous != nil && path == xrayVersionCache.path && os.SameFile(previous, info) &&
		previous.Size() == info.Size() && previous.ModTime().Equal(info.ModTime()) &&
		(xrayVersionCache.retryAfter.IsZero() || time.Now().Before(xrayVersionCache.retryAfter)) {
		return xrayVersionCache.version
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := xrayCommand(ctx, path, "version").Output()
	line, _, _ := strings.Cut(string(out), "\n")
	version := strings.TrimSpace(line)
	xrayVersionCache.path = path
	xrayVersionCache.info = info
	xrayVersionCache.retryAfter = time.Time{}
	if err != nil || version == "" {
		version = unavailable
		xrayVersionCache.retryAfter = time.Now().Add(10 * time.Second)
	}
	xrayVersionCache.version = version
	return version
}

func appendXrayEvent(level, eventType, message string) {
	e := XrayEvent{
		Time:    time.Now().Format("2006-01-02 15:04:05"),
		Level:   level,
		Type:    eventType,
		Message: message,
	}

	xrayEventsMu.Lock()
	xrayEvents = append(xrayEvents, e)
	if len(xrayEvents) > 500 {
		xrayEvents = xrayEvents[len(xrayEvents)-500:]
	}
	xrayEventsMu.Unlock()

	_ = os.MkdirAll("./data", 0o755)
	f, err := os.OpenFile("./data/xray-events.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		_, _ = f.WriteString(fmt.Sprintf("[%s] [%s] [%s] %s\n", e.Time, e.Level, e.Type, e.Message))
		_ = f.Close()
	}

	log.Printf("[XRAY][%s][%s] %s", level, eventType, message)
}

func getXrayEvents(limit int) []XrayEvent {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	xrayEventsMu.Lock()
	defer xrayEventsMu.Unlock()
	n := len(xrayEvents)
	if n <= limit {
		out := make([]XrayEvent, n)
		copy(out, xrayEvents)
		return out
	}
	out := make([]XrayEvent, limit)
	copy(out, xrayEvents[n-limit:])
	return out
}

func isXrayProcessAlive() bool {
	xrayMu.Lock()
	defer xrayMu.Unlock()
	if xrayProcess == nil {
		return false
	}
	if err := xrayProcess.Signal(syscall.Signal(0)); err != nil {
		xrayProcess = nil
		xrayRunning.Store(false)
		return false
	}
	return true
}

// triggerXrayReloadAsync 异步重载 Xray，避免前端请求因同步重启超时报错
func triggerXrayReloadAsync(reason string) {
	go func() {
		appendXrayEvent("INFO", "reload-async", "收到异步重载请求: "+reason)
		if err := stopXray(); err != nil {
			appendXrayEvent("ERROR", "reload-async", "停止 Xray 失败: "+err.Error())
			return
		}
		time.Sleep(200 * time.Millisecond)
		if err := startXray(); err != nil {
			appendXrayEvent("ERROR", "reload-async", "启动 Xray 失败: "+err.Error())
			return
		}
		appendXrayEvent("INFO", "reload-async", "Xray 异步重载完成: "+reason)
	}()
}

func handleXrayStatus(c *gin.Context) {
	c.JSON(200, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"running":  xrayRunning.Load(),
			"desired":  xrayDesiredRunning.Load(),
			"disabled": isXrayDisabled(),
			"version":  getXrayVersion(),
		},
	})
}

func handleXrayEvents(c *gin.Context) {
	limit := 100
	if q := strings.TrimSpace(c.Query("limit")); q != "" {
		if v, err := strconv.Atoi(q); err == nil {
			limit = v
		}
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": getXrayEvents(limit)})
}

func handleXrayStart(c *gin.Context) {
	if xrayRunning.Load() {
		c.JSON(400, gin.H{"code": 1, "message": "Xray 已在运行"})
		return
	}

	xrayDesiredRunning.Store(true)
	if err := startXray(); err != nil {
		appendXrayEvent("ERROR", "manual-start", "手动启动失败: "+err.Error())
		c.JSON(500, gin.H{"code": 1, "message": "启动失败: " + err.Error()})
		return
	}
	appendXrayEvent("INFO", "manual-start", "手动启动成功")

	c.JSON(200, gin.H{"code": 0, "message": "Xray 已启动"})
}

func handleXrayStop(c *gin.Context) {
	if !xrayRunning.Load() {
		c.JSON(400, gin.H{"code": 1, "message": "Xray 未运行"})
		return
	}

	xrayDesiredRunning.Store(false)
	if err := stopXray(); err != nil {
		appendXrayEvent("ERROR", "manual-stop", "手动停止失败: "+err.Error())
		c.JSON(500, gin.H{"code": 1, "message": "停止失败: " + err.Error()})
		return
	}
	appendXrayEvent("WARN", "manual-stop", "手动停止 Xray")

	c.JSON(200, gin.H{"code": 0, "message": "Xray 已停止"})
}

func handleXrayRestart(c *gin.Context) {
	xrayDesiredRunning.Store(true)
	stopXray()
	time.Sleep(1 * time.Second)

	if err := startXray(); err != nil {
		appendXrayEvent("ERROR", "manual-restart", "手动重启失败: "+err.Error())
		c.JSON(500, gin.H{"code": 1, "message": "重启失败: " + err.Error()})
		return
	}
	appendXrayEvent("INFO", "manual-restart", "手动重启成功")

	c.JSON(200, gin.H{"code": 0, "message": "Xray 已重启"})
}

func isXrayDisabled() bool {
	return os.Getenv("RXUI_XRAY_DISABLED") == "1"
}

func startXray() error {
	if isXrayDisabled() {
		return fmt.Errorf("Xray 已通过 RXUI_XRAY_DISABLED 禁用")
	}
	xrayMu.Lock()
	defer xrayMu.Unlock()
	if xrayProcess != nil {
		if err := xrayProcess.Signal(syscall.Signal(0)); err == nil {
			xrayRunning.Store(true)
			return nil
		}
		xrayProcess = nil
		xrayRunning.Store(false)
	}

	// 确保 Xray 已安装
	if err := ensureXrayInstalled(); err != nil {
		return fmt.Errorf("Xray 未安装: %v", err)
	}

	// 生成配置
	if err := generateXrayConfig(); err != nil {
		return fmt.Errorf("生成配置失败: %v", err)
	}

	// 启动 Xray
	xrayBin := getXrayBinPath()
	cmd := xrayCommand(context.Background(), xrayBin, "run", "-c", "./data/xray.json")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	xrayProcess = cmd.Process
	xrayRunning.Store(true)
	appendXrayEvent("INFO", "process-start", fmt.Sprintf("Xray 已启动 (pid=%d)", cmd.Process.Pid))

	go func() {
		err := cmd.Wait()
		xrayMu.Lock()
		if xrayProcess == cmd.Process {
			xrayRunning.Store(false)
			xrayProcess = nil
		}
		xrayMu.Unlock()
		if err != nil {
			appendXrayEvent("ERROR", "process-exit", "Xray 进程退出: "+err.Error())
		} else {
			appendXrayEvent("WARN", "process-exit", "Xray 进程已退出")
		}
	}()

	return nil
}

func stopXray() error {
	xrayMu.Lock()
	defer xrayMu.Unlock()
	if xrayProcess != nil {
		if err := xrayProcess.Kill(); err != nil {
			return err
		}
		appendXrayEvent("WARN", "process-kill", fmt.Sprintf("Xray 进程已停止 (pid=%d)", xrayProcess.Pid))
		xrayProcess = nil
	}
	xrayRunning.Store(false)
	return nil
}

func startXrayWatchdog() {
	appendXrayEvent("INFO", "watchdog", "Xray 守护已启动：异常退出将自动拉起")
	ticker := time.NewTicker(8 * time.Second)
	go func() {
		for range ticker.C {
			if !xrayDesiredRunning.Load() {
				continue
			}
			if isXrayProcessAlive() {
				continue
			}
			appendXrayEvent("WARN", "watchdog", "检测到 Xray 未运行，尝试自动重启")
			if err := startXray(); err != nil {
				appendXrayEvent("ERROR", "watchdog", "自动重启失败: "+err.Error())
			} else {
				appendXrayEvent("INFO", "watchdog", "自动重启成功")
			}
		}
	}()
}
