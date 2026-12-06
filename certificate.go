package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"rxui/internal/model"
)

func handleGetCertificates(c *gin.Context) {
	var certs []model.Certificate
	db.Find(&certs)
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": certs})
}

type certificateUpsertRequest struct {
	Domain      string `json:"domain"`
	CertFile    string `json:"certFile"`
	KeyFile     string `json:"keyFile"`
	CertContent string `json:"certContent"`
	KeyContent  string `json:"keyContent"`
	Remark      string `json:"remark"`
	AutoRenew   bool   `json:"autoRenew"`
}

func sanitizeDomainForCertPath(domain string) string {
	d := strings.TrimSpace(domain)
	if d == "" {
		d = "cert"
	}
	re := regexp.MustCompile(`[^a-zA-Z0-9._-]`)
	return re.ReplaceAllString(d, "_")
}

func ensureCertificateFiles(cert *model.Certificate) error {
	if strings.TrimSpace(cert.CertFile) != "" && strings.TrimSpace(cert.KeyFile) != "" {
		return nil
	}
	if strings.TrimSpace(cert.CertContent) == "" || strings.TrimSpace(cert.KeyContent) == "" {
		return nil
	}

	certDir := filepath.Join("data", "certs")
	if err := os.MkdirAll(certDir, 0o755); err != nil {
		return err
	}
	base := fmt.Sprintf("%s-%d", sanitizeDomainForCertPath(cert.Domain), time.Now().Unix())
	certPath := filepath.Join(certDir, base+".crt")
	keyPath := filepath.Join(certDir, base+".key")
	if err := os.WriteFile(certPath, []byte(strings.TrimSpace(cert.CertContent)+"\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(keyPath, []byte(strings.TrimSpace(cert.KeyContent)+"\n"), 0o600); err != nil {
		return err
	}
	cert.CertFile = certPath
	cert.KeyFile = keyPath
	return nil
}

func handleCreateCertificate(c *gin.Context) {
	var req certificateUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}

	if strings.TrimSpace(req.Domain) == "" {
		c.JSON(400, gin.H{"code": 1, "message": "domain 不能为空"})
		return
	}

	cert := model.Certificate{
		Domain:      strings.TrimSpace(req.Domain),
		CertFile:    strings.TrimSpace(req.CertFile),
		KeyFile:     strings.TrimSpace(req.KeyFile),
		CertContent: req.CertContent,
		KeyContent:  req.KeyContent,
		Remark:      req.Remark,
		AutoRenew:   req.AutoRenew,
	}
	if err := ensureCertificateFiles(&cert); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "证书落盘失败: " + err.Error()})
		return
	}
	fillCertMeta(&cert)
	db.Create(&cert)
	c.JSON(201, gin.H{"code": 0, "message": "创建成功", "data": cert})
}

func handleUpdateCertificate(c *gin.Context) {
	id := c.Param("id")
	var cert model.Certificate
	if err := db.First(&cert, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "证书不存在"})
		return
	}
	var req certificateUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "参数错误"})
		return
	}

	if strings.TrimSpace(req.Domain) != "" {
		cert.Domain = strings.TrimSpace(req.Domain)
	}
	if strings.TrimSpace(req.CertFile) != "" {
		cert.CertFile = strings.TrimSpace(req.CertFile)
	}
	if strings.TrimSpace(req.KeyFile) != "" {
		cert.KeyFile = strings.TrimSpace(req.KeyFile)
	}
	if strings.TrimSpace(req.CertContent) != "" {
		cert.CertContent = req.CertContent
	}
	if strings.TrimSpace(req.KeyContent) != "" {
		cert.KeyContent = req.KeyContent
	}
	cert.Remark = req.Remark
	cert.AutoRenew = req.AutoRenew

	if err := ensureCertificateFiles(&cert); err != nil {
		c.JSON(400, gin.H{"code": 1, "message": "证书落盘失败: " + err.Error()})
		return
	}
	fillCertMeta(&cert)
	db.Save(&cert)
	c.JSON(200, gin.H{"code": 0, "message": "更新成功", "data": cert})
}

func handleGetExpiringCertificates(c *gin.Context) {
	days := 30
	if q := c.Query("days"); q != "" {
		fmt.Sscanf(q, "%d", &days)
		if days <= 0 {
			days = 30
		}
	}

	deadline := time.Now().Add(time.Duration(days) * 24 * time.Hour)
	var certs []model.Certificate
	db.Where("expires_at IS NOT NULL AND expires_at != ? AND expires_at <= ?", time.Time{}, deadline).Order("expires_at asc").Find(&certs)

	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": certs})
}

func handleReloadCertificate(c *gin.Context) {
	id := c.Param("id")
	var cert model.Certificate
	if err := db.First(&cert, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "证书不存在"})
		return
	}
	fillCertMeta(&cert)
	db.Save(&cert)
	c.JSON(200, gin.H{"code": 0, "message": "证书信息已刷新", "data": cert})
}

func handleDeleteCertificate(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(400, gin.H{"code": 1, "message": "证书 ID 无效"})
		return
	}
	if err := deleteCertificateRecord(id); err != nil {
		status := 500
		if err == errSingBoxCertInUse {
			status = 409
		}
		c.JSON(status, gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "删除成功"})
}

func getAcmeStatus() (bool, []string) {
	missing := make([]string, 0)
	if strings.TrimSpace(getSetting("acmeEnabled")) != "true" {
		missing = append(missing, "请先在系统设置启用 ACME")
	}
	if strings.TrimSpace(getSetting("acmeEmail")) == "" {
		missing = append(missing, "acmeEmail")
	}
	provider := strings.TrimSpace(getSetting("acmeDnsProvider"))
	if provider == "" {
		missing = append(missing, "acmeDnsProvider")
	} else if provider == "cloudflare" {
		if strings.TrimSpace(getSetting("acmeDnsApiToken")) == "" {
			missing = append(missing, "acmeDnsApiToken")
		}
	} else {
		missing = append(missing, "暂不支持的 DNS provider: "+provider)
	}
	return len(missing) == 0, missing
}

func handleGetAcmeStatus(c *gin.Context) {
	ok, missing := getAcmeStatus()
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": gin.H{
		"configured": ok,
		"provider":   getSetting("acmeDnsProvider"),
		"email":      getSetting("acmeEmail"),
		"missing":    missing,
	}})
}

func runLegoRenew(domain string) error {
	ok, missing := getAcmeStatus()
	if !ok {
		return fmt.Errorf("ACME 配置不完整: %s", strings.Join(missing, ", "))
	}
	email := strings.TrimSpace(getSetting("acmeEmail"))
	dnsProvider := strings.TrimSpace(getSetting("acmeDnsProvider"))
	dnsToken := strings.TrimSpace(getSetting("acmeDnsApiToken"))

	basePath := "./data/lego"
	_ = os.MkdirAll(basePath, 0o755)

	cmd := exec.Command("lego",
		"--accept-tos",
		"--email", email,
		"--dns", dnsProvider,
		"--path", basePath,
		"-d", domain,
		"renew",
		"--days", "30",
	)
	cmd.Env = append(os.Environ(), "CLOUDFLARE_DNS_API_TOKEN="+dnsToken)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("lego renew 失败: %v, 输出: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func applyLegoCertFiles(cert *model.Certificate) error {
	basePath := "./data/lego/certificates"
	crt := filepath.Join(basePath, cert.Domain+".crt")
	key := filepath.Join(basePath, cert.Domain+".key")
	if _, err := os.Stat(crt); err != nil {
		return fmt.Errorf("未找到证书文件: %s", crt)
	}
	if _, err := os.Stat(key); err != nil {
		return fmt.Errorf("未找到私钥文件: %s", key)
	}

	if strings.TrimSpace(cert.CertFile) == "" {
		cert.CertFile = filepath.Join("data", "certs", cert.Domain+".crt")
	}
	if strings.TrimSpace(cert.KeyFile) == "" {
		cert.KeyFile = filepath.Join("data", "certs", cert.Domain+".key")
	}
	_ = os.MkdirAll(filepath.Dir(cert.CertFile), 0o755)
	_ = os.MkdirAll(filepath.Dir(cert.KeyFile), 0o755)

	crtBytes, err := os.ReadFile(crt)
	if err != nil {
		return err
	}
	keyBytes, err := os.ReadFile(key)
	if err != nil {
		return err
	}
	if err = os.WriteFile(cert.CertFile, crtBytes, 0o644); err != nil {
		return err
	}
	if err = os.WriteFile(cert.KeyFile, keyBytes, 0o600); err != nil {
		return err
	}
	cert.CertContent = string(crtBytes)
	cert.KeyContent = string(keyBytes)
	fillCertMeta(cert)
	return nil
}

func renewCertificate(cert *model.Certificate) error {
	if strings.TrimSpace(cert.Domain) == "" {
		return fmt.Errorf("证书域名为空")
	}
	if err := runLegoRenew(cert.Domain); err != nil {
		return err
	}
	if err := applyLegoCertFiles(cert); err != nil {
		return err
	}
	return db.Save(cert).Error
}

func handleRenewCertificate(c *gin.Context) {
	id := c.Param("id")
	var cert model.Certificate
	if err := db.First(&cert, id).Error; err != nil {
		c.JSON(404, gin.H{"code": 1, "message": "证书不存在"})
		return
	}
	if err := renewCertificate(&cert); err != nil {
		c.JSON(500, gin.H{"code": 1, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "续签成功", "data": cert})
}

func startCertRenewJob() {
	ticker := time.NewTicker(12 * time.Hour)
	go func() {
		for range ticker.C {
			var certs []model.Certificate
			db.Where("auto_renew = ?", true).Find(&certs)
			for i := range certs {
				if certs[i].ExpiresAt.IsZero() {
					continue
				}
				if time.Until(certs[i].ExpiresAt) > 30*24*time.Hour {
					continue
				}
				if err := renewCertificate(&certs[i]); err != nil {
					log.Printf("[WARN] cert renew failed (%s): %v", certs[i].Domain, err)
				} else {
					log.Printf("[INF] cert renewed: %s", certs[i].Domain)
				}
			}
		}
	}()
}

func fillCertMeta(cert *model.Certificate) {
	parsed := parseCert(cert.CertContent)
	if parsed == nil && cert.CertFile != "" {
		if b, err := os.ReadFile(cert.CertFile); err == nil {
			parsed = parseCert(string(b))
		}
	}
	if parsed != nil {
		cert.ExpiresAt = parsed.NotAfter
		cert.Issuer = parsed.Issuer.CommonName
	}
}

func parseCert(pemText string) *x509.Certificate {
	if strings.TrimSpace(pemText) == "" {
		return nil
	}
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return nil
	}
	crt, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil
	}
	return crt
}

// ===== 系统设置 API =====
