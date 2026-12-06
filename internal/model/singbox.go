package model

type SingBoxNode struct {
	ID            int      `json:"id" gorm:"primaryKey"`
	Name          string   `json:"name"`
	Protocol      Protocol `json:"protocol"`
	Host          string   `json:"host"`
	ServerName    string   `json:"serverName"`
	Port          int      `json:"port" gorm:"uniqueIndex"`
	CertificateID int      `json:"certificateId" gorm:"index"`
	TLSMode       string   `json:"tlsMode"`
	ACMEEmail     string   `json:"-"`
	TLSCertPEM    string   `json:"-"`
	TLSKeyPEM     string   `json:"-"`
	Password      string   `json:"-"`
	UUID          string   `json:"-"`
}

const (
	ProtocolHysteria2 Protocol = "hysteria2"
	ProtocolTUIC      Protocol = "tuic"
	ProtocolAnyTLS    Protocol = "anytls"
)

func (n SingBoxNode) Network() string {
	if n.Protocol == ProtocolAnyTLS {
		return "tcp"
	}
	return "udp"
}
