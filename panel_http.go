package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

type panelHTTP struct {
	handler http.Handler
	server  *http.Server // protected by proxyPortMu after startup
	port    string
}

func parsePanelPort(input string) (string, error) {
	port, err := strconv.ParseUint(strings.TrimSpace(input), 10, 16)
	if err != nil || port == 0 {
		return "", errors.New("面板端口必须在 1-65535")
	}
	return strconv.FormatUint(port, 10), nil
}

func reservePanelPort(port string) (net.Listener, error) {
	number, _ := strconv.Atoi(port)
	if number == 10085 {
		return nil, errors.New("面板端口不能使用 Xray 统计端口 10085")
	}
	if err := checkSingBoxPort(number, "tcp"); err != nil {
		return nil, err
	}
	var count int64
	if err := db.Model(&model.Inbound{}).Where("enable = ? AND port = ?", true, number).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("端口 %s 已被 Xray 入站使用", port)
	}
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, fmt.Errorf("面板无法监听端口 %s: %w", port, err)
	}
	return listener, nil
}

func (p *panelHTTP) start(port string) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	p.serve(listener)
	return nil
}

func (p *panelHTTP) serve(listener net.Listener) {
	server := &http.Server{Handler: p.handler}
	p.server = server
	p.port = strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	log.Printf("Rx-ui listening on %s", listener.Addr())
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Rx-ui HTTP server failed: %v", err)
		}
	}()
}

func (p *panelHTTP) stop() {
	proxyPortMu.Lock()
	defer proxyPortMu.Unlock()
	_ = p.server.Close()
	p.server = nil
}

func (p *panelHTTP) updateSettings(c *gin.Context) {
	var values map[string]string
	if err := c.ShouldBindJSON(&values); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}
	proxyPortMu.Lock()
	defer proxyPortMu.Unlock()
	if p.server == nil {
		c.JSON(503, gin.H{"code": 1, "message": "面板服务正在关闭"})
		return
	}
	var listener net.Listener
	if input, ok := values["webPort"]; ok {
		port, err := parsePanelPort(input)
		if err != nil {
			c.JSON(400, gin.H{"code": 1, "message": err.Error()})
			return
		}
		values["webPort"] = port
		if port != p.port && port != getSetting("webPort") {
			if strings.TrimSpace(os.Getenv("PORT")) != "" {
				c.JSON(409, gin.H{"code": 1, "message": "面板端口由 PORT 环境变量指定，请通过服务配置修改"})
				return
			}
			listener, err = reservePanelPort(port)
			if err != nil {
				c.JSON(409, gin.H{"code": 1, "message": err.Error()})
				return
			}
		}
	}
	if err := saveSettings(values); err != nil {
		if listener != nil {
			listener.Close()
		}
		c.JSON(500, gin.H{"code": 1, "message": "保存设置失败"})
		return
	}
	go reconcileFirewall()
	if listener == nil {
		c.JSON(200, gin.H{"code": 0, "message": "设置已更新"})
		return
	}
	previous, previousPort := p.server, p.port
	p.serve(listener)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := previous.Shutdown(ctx); err != nil {
			_ = previous.Close()
		}
	}()
	c.JSON(200, gin.H{"code": 0, "message": "面板端口已切换", "data": gin.H{"webPort": p.port, "previousWebPort": previousPort}})
}
