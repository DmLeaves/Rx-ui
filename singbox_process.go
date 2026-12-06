package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"rxui/internal/model"
)

var singBox struct {
	sync.Mutex
	wanted bool
	child  *singBoxChild
}

type singBoxChild struct {
	cmd  *exec.Cmd
	done chan struct{}
	err  error
	logs *singBoxLogs
}

var singBoxActive atomic.Pointer[singBoxChild]

func isSingBoxRunning() bool {
	child := singBoxActive.Load()
	if child == nil {
		return false
	}
	select {
	case <-child.done:
		return false
	default:
		return true
	}
}

func singBoxCommand(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	limit := strings.TrimSpace(os.Getenv("RXUI_SING_BOX_GOMEMLIMIT"))
	if limit == "" {
		limit = "32MiB"
	}
	cmd.Env = append(cmd.Environ(), "GOMEMLIMIT="+limit)
	return cmd
}

type singBoxLogs struct {
	ready chan struct{}
	once  sync.Once
	last  string
}

func (l *singBoxLogs) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("sing-box started")) {
		l.once.Do(func() { close(l.ready) })
	}
	if bytes.Contains(p, []byte("FATAL")) || (bytes.Contains(p, []byte("ERROR")) && bytes.Contains(p, []byte("certificate-provider/acme"))) {
		l.last = strings.TrimSpace(string(p[max(0, len(p)-2048):]))
	}
	return os.Stderr.Write(p)
}

func writeSingBoxConfig(config map[string]any) (string, error) {
	file, err := os.CreateTemp("./data", ".sing-box-*.json")
	if err != nil {
		return "", err
	}
	if err = json.NewEncoder(file).Encode(config); err != nil {
		file.Close()
		os.Remove(file.Name())
		return "", err
	}
	if err = file.Close(); err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func launchSingBox(bin, config string, timeout time.Duration) (*singBoxChild, error) {
	cmd := singBoxCommand(context.Background(), bin, "run", "-c", config)
	logs := &singBoxLogs{ready: make(chan struct{})}
	cmd.Stdout, cmd.Stderr = logs, logs
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	child := &singBoxChild{cmd: cmd, done: make(chan struct{}), logs: logs}
	go func() {
		child.err = cmd.Wait()
		close(child.done)
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-logs.ready:
		select {
		case <-child.done:
		default:
			return child, nil
		}
	case <-child.done:
	case <-timer.C:
		child.stop()
		return nil, fmt.Errorf("等待 sing-box 启动超时")
	}
	if logs.last != "" {
		return nil, fmt.Errorf("sing-box 启动失败: %s", logs.last)
	}
	return nil, fmt.Errorf("sing-box 启动失败: %v（详情见服务日志）", child.err)
}

func (child *singBoxChild) stop() {
	if err := child.cmd.Process.Signal(os.Interrupt); err == nil {
		timer := time.NewTimer(4 * time.Second)
		defer timer.Stop()
		select {
		case <-child.done:
			return
		case <-timer.C:
		}
	}
	_ = child.cmd.Process.Kill()
	<-child.done
}

const singBoxACMETimeout = 75 * time.Second

// Obtain the certificate before replacing a process that is serving other nodes.
// The runtime provider reads the same on-disk cache and manages renewals.
func prepareSingBoxACMELocked(node model.SingBoxNode) error {
	provider, err := singBoxACMEProvider(node)
	if err != nil {
		return err
	}
	storage := provider["data_directory"].(string)
	if hasSingBoxACMECertificate(storage, node.ServerName) {
		return nil
	}
	listener, err := net.Listen("tcp", ":80")
	if err != nil {
		return fmt.Errorf("%w: ACME HTTP 验证需要可监听的 TCP 80: %v", errSingBoxInput, err)
	}
	listener.Close()
	bin, err := ensureSingBoxInstalled()
	if err != nil {
		return err
	}
	config, err := writeSingBoxConfig(map[string]any{
		"log":                   map[string]any{"level": "info"},
		"certificate_providers": []map[string]any{provider},
		"outbounds":             []map[string]string{{"type": "direct"}},
	})
	if err != nil {
		return err
	}
	defer os.Remove(config)
	child, err := launchSingBox(bin, config, 8*time.Second)
	if err != nil {
		return fmt.Errorf("ACME 签发失败，请确认地址指向此主机且 TCP 80 公网可达: %w", err)
	}
	defer child.stop()
	deadline := time.NewTimer(singBoxACMETimeout)
	defer deadline.Stop()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if hasSingBoxACMECertificate(storage, node.ServerName) {
			return nil
		}
		select {
		case <-ticker.C:
		case <-child.done:
			return fmt.Errorf("ACME 签发进程提前退出: %v %s", child.err, child.logs.last)
		case <-deadline.C:
			child.stop()
			return fmt.Errorf("ACME 签发超时，请检查地址解析和公网 TCP 80 连通性。%s", child.logs.last)
		}
	}
}

// applySingBoxLocked validates the candidate before replacing the service.
// Callers restore the previous set of nodes on failure after stopping it.
func applySingBoxLocked(nodes []model.SingBoxNode) (stopped bool, err error) {
	if len(nodes) == 0 {
		stopSingBoxLocked()
		return true, nil
	}
	config, err := buildSingBoxConfig(nodes)
	if err != nil {
		return false, err
	}
	bin, err := ensureSingBoxInstalled()
	if err != nil {
		return false, err
	}
	file, err := writeSingBoxConfig(config)
	if err != nil {
		return false, err
	}
	defer os.Remove(file)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if out, err := singBoxCommand(ctx, bin, "check", "-c", file).CombinedOutput(); err != nil {
		return false, fmt.Errorf("sing-box 配置校验失败: %w %s", err, strings.TrimSpace(string(out)))
	}

	stopSingBoxLocked()
	timeout := 8 * time.Second
	if config["certificate_providers"] != nil {
		timeout = singBoxACMETimeout
	}
	child, err := launchSingBox(bin, file, timeout)
	if err != nil {
		return true, err
	}
	singBox.child = child
	singBoxActive.Store(child)
	return true, nil
}

func stopSingBoxLocked() {
	if child := singBox.child; child != nil {
		child.stop()
		singBox.child = nil
	}
	singBoxActive.Store(nil)
}

func stopSingBox() {
	singBox.Lock()
	defer singBox.Unlock()
	singBox.wanted = false
	stopSingBoxLocked()
}

func restoreSingBoxLocked(nodes []model.SingBoxNode) {
	if _, err := applySingBoxLocked(nodes); err != nil {
		log.Printf("恢复 sing-box 配置失败: %v", err)
	}
}

func startSingBoxWatchdog() {
	singBox.Lock()
	var count int64
	if err := db.Model(&model.SingBoxNode{}).Count(&count).Error; err != nil {
		log.Printf("读取 sing-box 节点数量失败: %v", err)
	}
	singBox.wanted = count > 0
	singBox.Unlock()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			singBox.Lock()
			if singBox.wanted && !isSingBoxRunning() {
				if nodes, err := loadSingBoxNodes(); err == nil {
					restoreSingBoxLocked(nodes)
				} else {
					log.Printf("读取 sing-box 节点失败: %v", err)
				}
			}
			singBox.Unlock()
			<-ticker.C
		}
	}()
}
