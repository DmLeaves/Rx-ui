package main

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"

	"rxui/internal/model"
)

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
