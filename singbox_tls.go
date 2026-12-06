package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io/fs"
	"math/big"
	"net"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rxui/internal/model"
)

const (
	singBoxExistingTLS = "existing"
	singBoxSelfSigned  = "self-signed"
	singBoxACME        = "acme"
)

func prepareSingBoxTLS(node *model.SingBoxNode, req singBoxDeployRequest) error {
	node.TLSMode = req.TLSMode
	if node.TLSMode == "" {
		node.TLSMode = singBoxSelfSigned
		if req.CertificateID > 0 {
			node.TLSMode = singBoxExistingTLS
		}
	}
	var cert model.Certificate
	switch node.TLSMode {
	case singBoxExistingTLS:
		if req.CertificateID <= 0 {
			return fmt.Errorf("%w: 请选择 TLS 证书", errSingBoxInput)
		}
		if err := db.First(&cert, req.CertificateID).Error; err != nil {
			return fmt.Errorf("无法读取 TLS 证书: %w", err)
		}
		node.CertificateID = cert.ID
		if node.ServerName == "" && validProxyHost(cert.Domain) {
			node.ServerName = cert.Domain
		}
		if node.Host == "" && validProxyHost(cert.Domain) {
			node.Host = cert.Domain
		}
	case singBoxSelfSigned, singBoxACME:
		if req.CertificateID != 0 {
			return fmt.Errorf("%w: 自动证书模式无需指定 certificateId", errSingBoxInput)
		}
	default:
		return fmt.Errorf("%w: tlsMode 须为 existing、self-signed 或 acme", errSingBoxInput)
	}
	if node.Host == "" {
		node.Host = node.ServerName
	}
	if node.ServerName == "" {
		node.ServerName = node.Host
	}
	if !validProxyHost(node.Host) || !validProxyHost(node.ServerName) {
		return fmt.Errorf("%w: 请填写客户端可访问的域名或 IP 地址", errSingBoxInput)
	}
	if node.TLSMode == singBoxExistingTLS {
		if err := validateSingBoxCertificate(cert, node.ServerName); err != nil {
			return fmt.Errorf("%w: %v", errSingBoxInput, err)
		}
	}
	if node.TLSMode == singBoxACME {
		node.ServerName = strings.ToLower(node.ServerName)
		if ip := net.ParseIP(node.ServerName); ip != nil {
			node.ServerName = ip.String()
		} else if !strings.Contains(node.ServerName, ".") {
			return fmt.Errorf("%w: ACME 需要完整域名或公网 IP", errSingBoxInput)
		}
		node.ACMEEmail = strings.TrimSpace(req.ACMEEmail)
		if node.ACMEEmail != "" {
			address, err := mail.ParseAddress(node.ACMEEmail)
			if err != nil || address.Address != node.ACMEEmail || len(node.ACMEEmail) > 254 {
				return fmt.Errorf("%w: ACME 邮箱格式无效", errSingBoxInput)
			}
		}
	}
	return nil
}

func setSingBoxSelfSigned(node *model.SingBoxNode, existing []model.SingBoxNode) error {
	for _, stored := range existing {
		if stored.TLSMode != singBoxSelfSigned || !strings.EqualFold(stored.ServerName, node.ServerName) || stored.TLSKeyPEM == "" {
			continue
		}
		block, _ := pem.Decode([]byte(stored.TLSCertPEM))
		if block != nil {
			cert, err := x509.ParseCertificate(block.Bytes)
			if err == nil && time.Until(cert.NotAfter) > 0 {
				node.TLSCertPEM, node.TLSKeyPEM = stored.TLSCertPEM, stored.TLSKeyPEM
				return nil
			}
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	now := time.Now()
	cert := &x509.Certificate{
		SerialNumber: serial, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if ip := net.ParseIP(node.ServerName); ip != nil {
		cert.IPAddresses = []net.IP{ip}
	} else {
		cert.DNSNames = []string{node.ServerName}
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		return err
	}
	private, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	node.TLSCertPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	node.TLSKeyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private}))
	return nil
}

func singBoxPEMLines(text string) []string {
	return strings.Split(strings.TrimSpace(text), "\n")
}

func singBoxACMEProvider(node model.SingBoxNode) (map[string]any, error) {
	provider := strings.TrimSpace(os.Getenv("RXUI_SING_BOX_ACME_CA"))
	if provider == "" {
		provider = "letsencrypt"
	}
	issuer := sha256.Sum256([]byte(provider))
	storage, err := filepath.Abs(filepath.Join("data", "sing-box-acme", fmt.Sprintf("%x", issuer[:16])))
	if err != nil {
		return nil, err
	}
	options := map[string]any{
		"type": "acme", "tag": "acme-" + node.ServerName,
		"domain": []string{node.ServerName}, "default_server_name": node.ServerName,
		"data_directory": storage, "disable_tls_alpn_challenge": true, "provider": provider,
	}
	if node.ACMEEmail != "" {
		options["email"] = node.ACMEEmail
	}
	return options, nil
}

func hasSingBoxACMECertificate(storage, serverName string) bool {
	// CertMagic stores the certificate, key and metadata under issuer/name.
	matched := false
	_ = filepath.WalkDir(filepath.Join(storage, "certificates"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".crt" {
			return nil
		}
		base := strings.TrimSuffix(path, ".crt")
		if _, err := os.Stat(base + ".json"); err != nil {
			return nil
		}
		pair, err := tls.LoadX509KeyPair(path, base+".key")
		if err != nil {
			return nil
		}
		leaf, err := x509.ParseCertificate(pair.Certificate[0])
		now := time.Now()
		if err == nil && !now.Before(leaf.NotBefore) && now.Before(leaf.NotAfter) && leaf.VerifyHostname(serverName) == nil {
			matched = true
			return fs.SkipAll
		}
		return nil
	})
	return matched
}
