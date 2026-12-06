package main

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	"rxui/internal/model"
)

func TestSingBoxRealityConfigAndShareLink(t *testing.T) {
	node := model.SingBoxNode{Protocol: model.ProtocolVLESS, Name: "节点 1", Host: "2001:db8::1", Port: 8443,
		UUID: "bf000d23-0752-40b4-affe-68f7707a9661"}
	if err := prepareSingBoxReality(&node, singBoxDeployRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := generateSingBoxRealityKeys(&node); err != nil {
		t.Fatal(err)
	}
	rawKey, err := base64.RawURLEncoding.DecodeString(node.RealityPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdh.X25519().NewPrivateKey(rawKey)
	if err != nil {
		t.Fatal(err)
	}
	if base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()) != node.RealityPublicKey {
		t.Fatal("public key does not match the server key")
	}
	config, err := buildSingBoxConfig([]model.SingBoxNode{node})
	if err != nil {
		t.Fatal(err)
	}
	inbound := config["inbounds"].([]map[string]any)[0]
	user := inbound["users"].([]map[string]string)[0]
	reality := inbound["tls"].(map[string]any)["reality"].(map[string]any)
	if user["uuid"] != node.UUID || user["flow"] != singBoxRealityFlow || reality["private_key"] != node.RealityPrivateKey {
		t.Fatal("VLESS identity or REALITY server key is missing from the server configuration")
	}
	view := viewSingBoxNode(node)
	link, err := url.Parse(view.Link)
	if err != nil {
		t.Fatal(err)
	}
	params := link.Query()
	if view.Network != "tcp" || link.Scheme != "vless" || link.Hostname() != node.Host || link.Port() != "8443" ||
		link.User.Username() != node.UUID || link.Fragment != node.Name || params.Get("security") != "reality" ||
		params.Get("sni") != singBoxRealitySNI || params.Get("pbk") != node.RealityPublicKey || params.Get("sid") != node.RealityShortID {
		t.Fatal("exported link does not match the server configuration")
	}
	response, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(response), node.RealityPrivateKey) {
		t.Fatal("server private key is exposed in the deploy response")
	}
}

func TestSingBoxRealityRejectsInvalidOptions(t *testing.T) {
	for _, test := range []struct {
		host string
		sni  string
		req  singBoxDeployRequest
	}{
		{"", "valid.example.com", singBoxDeployRequest{}},
		{"node.example.com", "127.0.0.1", singBoxDeployRequest{}},
		{"node.example.com", "https://valid.example.com", singBoxDeployRequest{}},
		{"node.example.com", "valid.example.com", singBoxDeployRequest{TLSMode: singBoxACME}},
		{"node.example.com", "valid.example.com", singBoxDeployRequest{CertificateID: 1}},
	} {
		node := model.SingBoxNode{Host: test.host, ServerName: test.sni}
		if err := prepareSingBoxReality(&node, test.req); !errors.Is(err, errSingBoxInput) {
			t.Errorf("expected an input error for host %q, SNI %q, and options %+v, got %v", test.host, test.sni, test.req, err)
		}
	}
}
