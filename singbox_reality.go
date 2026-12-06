package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"strings"

	"rxui/internal/model"
)

const (
	singBoxReality         = "reality"
	singBoxRealitySNI      = "www.microsoft.com"
	singBoxRealityFlow     = "xtls-rprx-vision"
	singBoxRealityClientFP = "chrome"
)

func prepareSingBoxReality(node *model.SingBoxNode, req singBoxDeployRequest) error {
	if (req.TLSMode != "" && req.TLSMode != singBoxReality) || req.CertificateID != 0 || req.ACMEEmail != "" {
		return fmt.Errorf("%w: VLESS 使用 REALITY，无需证书或 ACME 邮箱", errSingBoxInput)
	}
	if !validProxyHost(node.Host) {
		return fmt.Errorf("%w: 请填写客户端连接的服务器域名或 IP 地址", errSingBoxInput)
	}
	if node.ServerName == "" {
		node.ServerName = singBoxRealitySNI
	}
	node.ServerName = strings.ToLower(node.ServerName)
	if !validProxyHost(node.ServerName) || !strings.Contains(node.ServerName, ".") || net.ParseIP(node.ServerName) != nil {
		return fmt.Errorf("%w: REALITY SNI 须为支持 TLS 1.3 的 HTTPS 域名", errSingBoxInput)
	}
	node.TLSMode = singBoxReality
	return nil
}

func generateSingBoxRealityKeys(node *model.SingBoxNode) error {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	var shortID [8]byte
	if _, err := rand.Read(shortID[:]); err != nil {
		return err
	}
	node.RealityPrivateKey = base64.RawURLEncoding.EncodeToString(key.Bytes())
	node.RealityPublicKey = base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	node.RealityShortID = hex.EncodeToString(shortID[:])
	return nil
}
