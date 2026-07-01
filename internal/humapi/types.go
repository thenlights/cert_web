package humapi

type CertificateInfo struct {
	Expiration string   `json:"Expiration"`
	ExpiresIn  int      `json:"ExpiresIn"`
	Sans       []string `json:"Sans"`
	Issuer     string   `json:"Issuer"`
	SubjectOrg string   `json:"SubjectOrg"`
	CommonName string   `json:"CommonName"`
	Version    int      `json:"Version"`
	Domain     string   `json:"Domain"`
	HostName   string   `json:"HostName"`
	IP         string   `json:"IP"`
}

type certificateResponse struct {
	Info string `json:"info"`
}

type heartbeatResponse struct {
	Message string `json:"message"`
}
