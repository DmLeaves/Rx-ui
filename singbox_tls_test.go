package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"strings"
	"testing"

	"rxui/internal/model"
)

func TestSingBoxSelfSignedHysteria2ShareLink(t *testing.T) {
	node := model.SingBoxNode{Protocol: model.ProtocolHysteria2, Name: "测试节点", Host: "2001:db8::1",
		ServerName: "tls.example.test", Port: 15499, Password: "pass@word"}
	if err := prepareSingBoxTLS(&node, singBoxDeployRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := setSingBoxSelfSigned(&node, nil); err != nil {
		t.Fatal(err)
	}
	view := viewSingBoxNode(node)
	link, err := url.Parse(view.Link)
	if err != nil || link.User == nil {
		t.Fatal("invalid Hysteria2 share link")
	}
	if link.Scheme != "hysteria2" || link.Host != "[2001:db8::1]:15499" || link.Path != "/" ||
		link.User.Username() != node.Password || link.Fragment != node.Name {
		t.Fatal("share link does not match the Hysteria2 node")
	}
	block, _ := pem.Decode([]byte(node.TLSCertPEM))
	if block == nil {
		t.Fatal("server certificate PEM is missing")
	}
	fingerprint := sha256.Sum256(block.Bytes)
	query := link.Query()
	if query.Get("pinSHA256") != hex.EncodeToString(fingerprint[:]) || query.Get("insecure") != "1" || query.Get("sni") != node.ServerName {
		t.Fatal("share link does not pin the server certificate")
	}
	clientTLS := view.ClientOutbound["tls"].(map[string]any)
	if clientTLS["certificate"] == nil || clientTLS["insecure"] != nil {
		t.Fatal("client JSON must still trust the exported certificate")
	}
	node.TLSCertPEM = "invalid PEM"
	if viewSingBoxNode(node).Link != "" {
		t.Fatal("a self-signed node must not share a link without a pin")
	}
}

func TestSingBoxSelfSignedExport(t *testing.T) {
	node := model.SingBoxNode{Protocol: model.ProtocolTUIC, Host: "2001:db8::1", Port: 14443}
	if err := prepareSingBoxTLS(&node, singBoxDeployRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := setSingBoxSelfSigned(&node, nil); err != nil {
		t.Fatal(err)
	}
	view := viewSingBoxNode(node)
	if view.TLSMode != singBoxSelfSigned || view.Link != "" {
		t.Fatal("self-signed deployment should export a trusted client configuration")
	}
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "PRIVATE KEY") || strings.Contains(string(data), `"insecure":true`) {
		t.Fatal("unsafe TLS material in export")
	}
	clientTLS := view.ClientOutbound["tls"].(map[string]any)
	publicPEM := []byte(strings.Join(clientTLS["certificate"].([]string), "\n"))
	block, _ := pem.Decode(publicPEM)
	if block == nil {
		t.Fatal("exported trust certificate is missing")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	if _, err := cert.Verify(x509.VerifyOptions{DNSName: node.Host, Roots: roots}); err != nil {
		t.Fatal(err)
	}
	second := model.SingBoxNode{TLSMode: singBoxSelfSigned, ServerName: node.ServerName}
	if err := setSingBoxSelfSigned(&second, []model.SingBoxNode{node}); err != nil || second.TLSCertPEM != node.TLSCertPEM {
		t.Fatalf("expected to reuse the certificate for the same name: %v", err)
	}
}
