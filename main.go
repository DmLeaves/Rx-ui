package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"rxui/internal/model"
	"rxui/internal/web"
)

var (
	db          *gorm.DB
	xrayProcess *os.Process
	xrayRunning atomic.Bool
	startTime   = time.Now()

	xrayMu             sync.Mutex
	xrayDesiredRunning atomic.Bool
	xrayEventsMu       sync.Mutex
	xrayEvents         = make([]XrayEvent, 0, 200)
)

func initDatabase() {
	const databasePath = "./data/rx-ui.db"
	if err := os.MkdirAll("./data", 0700); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}
	// The database contains account credentials and generated TLS private keys.
	file, err := os.OpenFile(databasePath, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		log.Fatalf("Failed to open database file: %v", err)
	}
	modeErr := file.Chmod(0600)
	closeErr := file.Close()
	if modeErr != nil || closeErr != nil {
		log.Fatalf("Failed to secure database file: %v %v", modeErr, closeErr)
	}

	db, err = gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to access SQLite connection pool: %v", err)
	}
	// SQLite serializes writes. A single connection also shares one page cache.
	sqlDB.SetMaxOpenConns(1)

	// 自动迁移
	if err := db.AutoMigrate(&model.User{}, &model.Inbound{}, &model.Client{}, &model.Certificate{}, &model.FirewallRule{}, &model.Setting{}, &model.ControlAuditLog{}, &model.ChainedProxy{}, &model.SingBoxNode{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 创建默认用户（如果不存在）
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count == 0 {
		defaultUser := &model.User{Username: "admin", Password: "admin123", Enable: true}
		db.Create(defaultUser)
		log.Println("Created default user: admin / admin123")
	}

	loadSettingsFromDB()
	ensureAuthSecret() // 确保会话令牌签名密钥存在

	// 为缺少订阅令牌的历史客户端回填
	var noTokenClients []model.Client
	db.Where("sub_token = '' OR sub_token IS NULL").Find(&noTokenClients)
	for _, cl := range noTokenClients {
		db.Model(&model.Client{}).Where("id = ?", cl.ID).Update("sub_token", randHexToken())
	}
}

func handleSettingCLI(args []string) error {
	fs := flag.NewFlagSet("setting", flag.ExitOnError)
	show := fs.Bool("show", false, "show current settings")
	port := fs.String("port", "", "set panel port")
	username := fs.String("username", "", "set admin username")
	password := fs.String("password", "", "set admin password")
	reset := fs.Bool("reset", false, "reset panel settings to defaults")
	_ = fs.Parse(args)

	if *reset {
		for k, v := range defaultSettings {
			setSetting(k, v)
		}
		fmt.Println("面板设置已重置为默认值")
	}

	if strings.TrimSpace(*port) != "" {
		value, err := parsePanelPort(*port)
		if err != nil {
			return err
		}
		if value != getSetting("webPort") {
			listener, err := reservePanelPort(value)
			if err != nil {
				return err
			}
			defer listener.Close()
		}
		if err := saveSettings(map[string]string{"webPort": value}); err != nil {
			return fmt.Errorf("保存面板端口失败: %w", err)
		}
		fmt.Printf("面板端口已设置为: %s\n", value)
	}

	if strings.TrimSpace(*username) != "" || strings.TrimSpace(*password) != "" {
		var user model.User
		if err := db.Order("id asc").First(&user).Error; err != nil {
			return fmt.Errorf("查找管理员失败: %w", err)
		}
		updates := make(map[string]any)
		if strings.TrimSpace(*username) != "" {
			updates["username"] = strings.TrimSpace(*username)
		}
		if strings.TrimSpace(*password) != "" {
			updates["password"] = strings.TrimSpace(*password)
		}
		accountDB := db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Silent)})
		if err := accountDB.Model(&user).Updates(updates).Error; err != nil {
			return fmt.Errorf("保存管理员账号失败，请检查用户名是否已被使用")
		}
		fmt.Println("管理员账号信息已更新")
	}

	if *show || (*port == "" && *username == "" && *password == "" && !*reset) {
		fmt.Printf("webPort: %s\n", getSetting("webPort"))
		fmt.Printf("webBasePath: %s\n", getSetting("webBasePath"))
		fmt.Printf("timeZone: %s\n", getSetting("timeZone"))
		var user model.User
		if err := db.Order("id asc").First(&user).Error; err == nil {
			fmt.Printf("username: %s\n", user.Username)
		}
	}
	return nil
}

func main() {
	initDatabase()

	if len(os.Args) > 1 && os.Args[1] == "setting" {
		if err := handleSettingCLI(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	// 启动面板时自动启动 Xray（安装后/重启后无需手动启动）
	if !isXrayDisabled() {
		xrayDesiredRunning.Store(true)
		if err := startXray(); err != nil {
			log.Printf("警告: Xray 自动启动失败: %v", err)
			appendXrayEvent("ERROR", "boot-start", "面板启动时自动拉起 Xray 失败: "+err.Error())
		} else {
			log.Printf("Xray 已自动启动")
			appendXrayEvent("INFO", "boot-start", "面板启动时已自动拉起 Xray")
		}
		startXrayWatchdog()
	}

	// 设置 Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	panel := &panelHTTP{handler: r}

	// 设置 API 路由
	api := r.Group("/api/v1")
	api.Use(authMiddleware()) // 统一鉴权：白名单(登录/健康/订阅/AI发现与签名接口)外均需有效登录令牌
	{
		// 健康检查
		api.GET("/health", handleHealth)

		// 认证 API
		auth := api.Group("/auth")
		{
			auth.POST("/login", handleLogin)
			auth.GET("/me", handleMe)
		}

		// 入站规则 API
		api.GET("/inbounds", handleGetInbounds)
		api.POST("/inbounds", handleCreateInbound)
		api.PUT("/inbounds/:id", handleUpdateInbound)
		api.DELETE("/inbounds/:id", handleDeleteInbound)
		api.POST("/inbounds/:id/resetTraffic", handleResetInboundTraffic)
		api.GET("/sing-box/nodes", handleSingBoxList)
		api.POST("/sing-box/nodes", handleSingBoxDeploy)
		api.DELETE("/sing-box/nodes/:id", handleSingBoxDelete)

		// 客户端 API（使用 /clients 独立路由）
		api.GET("/clients", handleGetClients)    // ?inboundId=xxx
		api.POST("/clients", handleCreateClient) // body 包含 inboundId
		api.PUT("/clients/:id", handleUpdateClient)
		api.DELETE("/clients/:id", handleDeleteClient)
		api.PUT("/clients/:id/proxy", handleSetClientProxy) // 设置/清除客户端的连锁代理

		// 连锁代理（上游代理链）API
		proxies := api.Group("/proxies")
		{
			proxies.GET("", handleGetProxies)
			proxies.POST("", handleCreateProxy)
			proxies.PUT("/:id", handleUpdateProxy)
			proxies.DELETE("/:id", handleDeleteProxy)
		}

		// 用户管理 API
		users := api.Group("/users")
		{
			users.GET("", handleGetUsers)
			users.POST("", handleCreateUser)
			users.PUT("/:id/password", handleChangePassword)
			users.DELETE("/:id", handleDeleteUser)
		}

		// 证书管理 API
		certs := api.Group("/certificates")
		{
			certs.GET("", handleGetCertificates)
			certs.GET("/expiring", handleGetExpiringCertificates)
			certs.POST("", handleCreateCertificate)
			certs.PUT("/:id", handleUpdateCertificate)
			certs.GET("/acme/status", handleGetAcmeStatus)
			certs.POST("/:id/reload", handleReloadCertificate)
			certs.POST("/:id/renew", handleRenewCertificate)
			certs.DELETE("/:id", handleDeleteCertificate)
		}

		// 系统设置 API
		api.GET("/settings", handleGetSettings)
		api.PUT("/settings", panel.updateSettings)

		// Control API（AI 直连）
		control := api.Group("/control")
		{
			control.GET("/bootstrap", handleControlBootstrap)
			control.GET("/discovery", handleControlDiscovery)
			control.GET("/manifest", handleControlManifest)
			control.GET("/errors", handleControlErrors)
			control.GET("/skill", handleControlSkill)
			control.POST("/query", handleControlQuery)
			control.POST("/exec", handleControlExec)
			control.GET("/clients", handleControlListClients)
			control.POST("/clients", handleControlUpsertClient)
			control.POST("/clients/generate", handleControlGenerateClient)
			control.DELETE("/clients/:id", handleControlDeleteClient)
			control.GET("/clients/:id/export", handleControlExportClient)
			control.GET("/client-link", handleControlGetClientLink)
			control.GET("/audit", handleControlAuditList)
		}

		// 防火墙管理 API
		firewall := api.Group("/firewall")
		{
			firewall.GET("/rules", handleListFirewallRules)
			firewall.POST("/rules", handleCreateFirewallRule)
			firewall.PUT("/rules/:id", handleUpdateFirewallRule)
			firewall.DELETE("/rules/:id", handleDeleteFirewallRule)
			firewall.POST("/reconcile", handleReconcileFirewall)
		}

		// Xray 控制 API
		xray := api.Group("/xray")
		{
			xray.GET("/status", handleXrayStatus)
			xray.GET("/events", handleXrayEvents)
			xray.POST("/start", handleXrayStart)
			xray.POST("/stop", handleXrayStop)
			xray.POST("/restart", handleXrayRestart)
		}

		// 流量统计 API
		api.GET("/traffic", handleGetTraffic)
		api.GET("/traffic/:tag", handleGetTrafficByTag)

		// 系统信息 API
		api.GET("/system/status", handleSystemStatus)

		// 订阅 API
		api.GET("/sub", handleSubscription)              // 全量(管理员，需登录)
		api.GET("/sub/:token", handleClientSubscription) // 每客户端(公开，凭订阅 token)
	}

	// 设置静态文件服务
	if err := web.SetupStaticFiles(r); err != nil {
		log.Printf("Warning: Failed to setup static files: %v", err)
	}

	// 启动后台任务
	startTrafficSyncJob()
	startCertRenewJob()
	startSingBoxWatchdog()
	go reconcileFirewall()

	// 启动服务器（优先级：PORT 环境变量 > settings.webPort > 默认 54321）
	port := strings.TrimSpace(getSetting("webPort"))
	if port == "" {
		port = "54321"
	}
	if p := os.Getenv("PORT"); strings.TrimSpace(p) != "" {
		port = strings.TrimSpace(p)
	}

	if err := panel.start(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	panel.stop()
	stopXray()
	stopSingBox()
	time.Sleep(1 * time.Second)
	log.Println("Goodbye!")
}

// ===== 健康检查 =====
