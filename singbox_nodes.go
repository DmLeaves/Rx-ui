package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"rxui/internal/model"
)

var (
	errSingBoxInput = errors.New("参数无效")
	proxyPortMu     sync.Mutex
	proxyHostRE     = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$`)
)

type singBoxDeployRequest struct {
	Protocol      model.Protocol `json:"protocol"`
	Name          string         `json:"name"`
	Host          string         `json:"host"`
	ServerName    string         `json:"serverName"`
	Port          int            `json:"port"`
	CertificateID int            `json:"certificateId"`
	TLSMode       string         `json:"tlsMode"`
	ACMEEmail     string         `json:"acmeEmail"`
}

type singBoxNodeView struct {
	model.SingBoxNode
	Network        string         `json:"network"`
	Link           string         `json:"link,omitempty"`
	ClientOutbound map[string]any `json:"clientOutbound"`
	ClientConfig   map[string]any `json:"clientConfig"`
}

func loadSingBoxNodes() ([]model.SingBoxNode, error) {
	nodes := make([]model.SingBoxNode, 0)
	err := db.Order("id asc").Find(&nodes).Error
	return nodes, err
}

func validProxyHost(host string) bool {
	return net.ParseIP(host) != nil || (len(host) <= 253 && proxyHostRE.MatchString(host))
}

func validateSingBoxCertificate(cert model.Certificate, serverName string) error {
	if cert.CertFile == "" || cert.KeyFile == "" {
		return fmt.Errorf("证书 %d 缺少证书或私钥文件", cert.ID)
	}
	pair, err := tls.LoadX509KeyPair(cert.CertFile, cert.KeyFile)
	if err != nil {
		return fmt.Errorf("证书 %d 无法加载: %w", cert.ID, err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return err
	}
	if now := time.Now(); now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return fmt.Errorf("证书 %d 当前不在有效期内", cert.ID)
	}
	if err := leaf.VerifyHostname(serverName); err != nil {
		return fmt.Errorf("证书 %d 不覆盖 SNI %s", cert.ID, serverName)
	}
	return nil
}

func buildSingBoxConfig(nodes []model.SingBoxNode) (map[string]any, error) {
	inbounds := make([]map[string]any, 0, len(nodes))
	certs := make(map[int]model.Certificate)
	providers := make([]map[string]any, 0)
	providerTags := make(map[string]bool)
	for _, node := range nodes {
		security := map[string]any{"enabled": true}
		switch node.TLSMode {
		case singBoxReality:
			security["server_name"] = node.ServerName
			security["reality"] = map[string]any{
				"enabled": true, "private_key": node.RealityPrivateKey, "short_id": []string{node.RealityShortID},
				"handshake": map[string]any{"server": node.ServerName, "server_port": 443},
			}
		case singBoxSelfSigned:
			security["certificate"] = singBoxPEMLines(node.TLSCertPEM)
			security["key"] = singBoxPEMLines(node.TLSKeyPEM)
		case singBoxACME:
			tag := "acme-" + node.ServerName
			security["certificate_provider"] = tag
			if !providerTags[tag] {
				provider, err := singBoxACMEProvider(node)
				if err != nil {
					return nil, err
				}
				providers = append(providers, provider)
				providerTags[tag] = true
			}
		default: // Rows created before TLS modes use the imported certificate.
			cert, ok := certs[node.CertificateID]
			if !ok {
				if err := db.First(&cert, node.CertificateID).Error; err != nil {
					return nil, fmt.Errorf("无法读取节点证书 %d: %w", node.CertificateID, err)
				}
				certs[node.CertificateID] = cert
			}
			certPath, err := filepath.Abs(cert.CertFile)
			if err != nil {
				return nil, err
			}
			keyPath, err := filepath.Abs(cert.KeyFile)
			if err != nil {
				return nil, err
			}
			security["certificate_path"], security["key_path"] = certPath, keyPath
		}
		tag := fmt.Sprintf("%s-%d", node.Protocol, node.Port)
		user := map[string]string{"name": tag, "password": node.Password}
		inbound := map[string]any{
			"type": node.Protocol, "tag": tag, "listen": "::", "listen_port": node.Port,
			"users": []map[string]string{user}, "tls": security,
		}
		switch node.Protocol {
		case model.ProtocolVLESS:
			delete(user, "password")
			user["uuid"] = node.UUID
			user["flow"] = singBoxRealityFlow
		case model.ProtocolTUIC:
			user["uuid"] = node.UUID
			security["alpn"] = []string{"h3"}
			inbound["congestion_control"] = "cubic"
		}
		inbounds = append(inbounds, inbound)
	}
	config := map[string]any{
		"log":       map[string]any{"level": "info"},
		"inbounds":  inbounds,
		"outbounds": []map[string]string{{"type": "direct", "tag": "direct"}},
		"dns":       map[string]any{"servers": []map[string]string{{"type": "local", "tag": "system"}}},
		"route": map[string]any{"final": "direct", "rules": []map[string]any{
			{"action": "resolve", "server": "system"},
			{"ip_is_private": true, "action": "reject"},
		}},
	}
	if len(providers) > 0 {
		config["certificate_providers"] = providers
	}
	return config, nil
}

func viewSingBoxNode(node model.SingBoxNode) singBoxNodeView {
	if node.TLSMode == "" {
		node.TLSMode = singBoxExistingTLS
	}
	query := url.Values{"sni": {node.ServerName}}
	user := url.User(node.Password)
	security := map[string]any{"enabled": true, "server_name": node.ServerName}
	shareLink := node.TLSMode != singBoxSelfSigned
	if node.TLSMode == singBoxSelfSigned {
		security["certificate"] = singBoxPEMLines(node.TLSCertPEM)
		if node.Protocol == model.ProtocolHysteria2 {
			block, _ := pem.Decode([]byte(node.TLSCertPEM))
			if block != nil && block.Type == "CERTIFICATE" {
				fingerprint := sha256.Sum256(block.Bytes)
				query.Set("insecure", "1")
				query.Set("pinSHA256", hex.EncodeToString(fingerprint[:]))
				shareLink = true
			}
		}
	}
	client := map[string]any{
		"type": node.Protocol, "tag": node.Name, "server": node.Host, "server_port": node.Port,
		"password": node.Password, "tls": security,
	}
	switch node.Protocol {
	case model.ProtocolVLESS:
		user = url.User(node.UUID)
		query.Set("type", "tcp")
		query.Set("encryption", "none")
		query.Set("security", "reality")
		query.Set("flow", singBoxRealityFlow)
		query.Set("fp", singBoxRealityClientFP)
		query.Set("pbk", node.RealityPublicKey)
		query.Set("sid", node.RealityShortID)
		security["utls"] = map[string]any{"enabled": true, "fingerprint": singBoxRealityClientFP}
		security["reality"] = map[string]any{"enabled": true, "public_key": node.RealityPublicKey, "short_id": node.RealityShortID}
		delete(client, "password")
		client["uuid"] = node.UUID
		client["flow"] = singBoxRealityFlow
	case model.ProtocolTUIC:
		user = url.UserPassword(node.UUID, node.Password)
		query.Set("congestion_control", "cubic")
		query.Set("alpn", "h3")
		security["alpn"] = []string{"h3"}
		client["uuid"] = node.UUID
		client["congestion_control"] = "cubic"
	}
	link := ""
	if shareLink {
		uri := url.URL{Scheme: string(node.Protocol), User: user, Host: net.JoinHostPort(node.Host, strconv.Itoa(node.Port)),
			Path: "/", RawQuery: query.Encode(), Fragment: node.Name}
		if node.Protocol == model.ProtocolVLESS {
			uri.Path = ""
		}
		link = uri.String()
	}
	configuredOutbound := maps.Clone(client)
	configuredOutbound["tag"] = "proxy"
	clientConfig := map[string]any{
		"inbounds":  []map[string]any{{"type": "mixed", "listen": "127.0.0.1", "listen_port": 2080}},
		"outbounds": []map[string]any{configuredOutbound},
		"route":     map[string]string{"final": "proxy"},
	}
	return singBoxNodeView{SingBoxNode: node, Network: node.Network(), Link: link, ClientOutbound: client, ClientConfig: clientConfig}
}

func listSingBoxNodes() ([]singBoxNodeView, error) {
	nodes, err := loadSingBoxNodes()
	if err != nil {
		return nil, err
	}
	result := make([]singBoxNodeView, 0, len(nodes))
	for _, node := range nodes {
		result = append(result, viewSingBoxNode(node))
	}
	return result, nil
}

func checkSingBoxPort(port int, network string) error {
	var count int64
	query := db.Model(&model.SingBoxNode{}).Where("port = ?", port)
	if port == 80 && network == "tcp" {
		query = query.Or("tls_mode = ?", singBoxACME)
	}
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		if port == 80 && network == "tcp" {
			return fmt.Errorf("%w: TCP 80 已被 sing-box 节点或 ACME 验证使用", errSingBoxInput)
		}
		return fmt.Errorf("%w: 端口 %d 已被 sing-box 节点使用", errSingBoxInput, port)
	}
	return nil
}

func chooseSingBoxPort(node model.SingBoxNode) (int, error) {
	port := node.Port
	if port == 80 && node.Network() == "tcp" && node.TLSMode == singBoxACME {
		return 0, fmt.Errorf("%w: ACME 需要为 HTTP 验证保留 TCP 80，请选择其他节点端口", errSingBoxInput)
	}
	if node.Network() == "udp" {
		conn, err := net.ListenPacket("udp", fmt.Sprintf(":%d", port))
		if err != nil {
			return 0, fmt.Errorf("%w: UDP 端口不可用: %v", errSingBoxInput, err)
		}
		defer conn.Close()
		port = conn.LocalAddr().(*net.UDPAddr).Port
	} else {
		conn, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err != nil {
			return 0, fmt.Errorf("%w: TCP 端口不可用: %v", errSingBoxInput, err)
		}
		defer conn.Close()
		port = conn.Addr().(*net.TCPAddr).Port
	}
	if err := checkSingBoxPort(port, node.Network()); err != nil {
		return 0, err
	}
	var count int64
	if err := db.Model(&model.Inbound{}).Where("port = ?", port).Count(&count).Error; err != nil {
		return 0, err
	}
	panelPort, _ := strconv.Atoi(getSetting("webPort"))
	if count != 0 || port == panelPort || port == 10085 {
		return 0, fmt.Errorf("%w: 端口 %d 已被 Rx-ui 或 Xray 使用", errSingBoxInput, port)
	}
	return port, nil
}

func deploySingBox(req singBoxDeployRequest) (singBoxNodeView, error) {
	var result singBoxNodeView
	switch req.Protocol {
	case model.ProtocolVLESS, model.ProtocolHysteria2, model.ProtocolTUIC, model.ProtocolAnyTLS:
	default:
		return result, fmt.Errorf("%w: protocol 须为 vless、hysteria2、tuic 或 anytls", errSingBoxInput)
	}
	if req.Port < 0 || req.Port > 65535 || len(req.Name) > 256 {
		return result, fmt.Errorf("%w: 请填写合法的端口和名称", errSingBoxInput)
	}
	proxyPortMu.Lock()
	defer proxyPortMu.Unlock()
	singBox.Lock()
	defer singBox.Unlock()
	node := model.SingBoxNode{Protocol: req.Protocol, Port: req.Port,
		Name: strings.TrimSpace(req.Name), Host: strings.TrimSpace(req.Host), ServerName: strings.TrimSpace(req.ServerName)}
	prepareTLS := prepareSingBoxTLS
	if node.Protocol == model.ProtocolVLESS {
		prepareTLS = prepareSingBoxReality
	}
	if err := prepareTLS(&node, req); err != nil {
		return result, err
	}
	var err error
	node.Port, err = chooseSingBoxPort(node)
	if err != nil {
		return result, err
	}
	if node.Name == "" {
		node.Name = fmt.Sprintf("%s-%d", node.Protocol, node.Port)
	}
	if node.Protocol != model.ProtocolVLESS {
		var secret [24]byte
		if _, err := rand.Read(secret[:]); err != nil {
			return result, err
		}
		node.Password = hex.EncodeToString(secret[:])
	}
	if node.Protocol == model.ProtocolTUIC || node.Protocol == model.ProtocolVLESS {
		id, err := uuid.NewRandom()
		if err != nil {
			return result, err
		}
		node.UUID = id.String()
	}
	previous, err := loadSingBoxNodes()
	if err != nil {
		return result, err
	}
	switch node.TLSMode {
	case singBoxReality:
		if err := generateSingBoxRealityKeys(&node); err != nil {
			return result, err
		}
	case singBoxSelfSigned:
		if err := setSingBoxSelfSigned(&node, previous); err != nil {
			return result, err
		}
	case singBoxACME:
		if err := prepareSingBoxACMELocked(node); err != nil {
			return result, err
		}
	}
	stopped, err := applySingBoxLocked(append(previous, node))
	if err != nil {
		if stopped {
			restoreSingBoxLocked(previous)
		}
		return result, err
	}
	if err := db.Create(&node).Error; err != nil {
		restoreSingBoxLocked(previous)
		return result, err
	}
	singBox.wanted = true
	go reconcileFirewall()
	return viewSingBoxNode(node), nil
}

func deleteSingBoxNode(id int) error {
	if id <= 0 {
		return errSingBoxInput
	}
	singBox.Lock()
	defer singBox.Unlock()
	previous, err := loadSingBoxNodes()
	if err != nil {
		return err
	}
	nodes := make([]model.SingBoxNode, 0, len(previous))
	for _, node := range previous {
		if node.ID != id {
			nodes = append(nodes, node)
		}
	}
	if len(nodes) == len(previous) {
		return gorm.ErrRecordNotFound
	}
	stopped, err := applySingBoxLocked(nodes)
	if err != nil {
		if stopped {
			restoreSingBoxLocked(previous)
		}
		return err
	}
	if err := db.Delete(&model.SingBoxNode{}, id).Error; err != nil {
		restoreSingBoxLocked(previous)
		return err
	}
	singBox.wanted = len(nodes) > 0
	go reconcileFirewall()
	return nil
}
