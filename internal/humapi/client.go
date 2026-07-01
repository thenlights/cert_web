package humapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) GetCertificate(ctx context.Context, domain string) (CertificateInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/certificate/"+url.PathEscape(domain), nil)
	if err != nil {
		return CertificateInfo{}, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return CertificateInfo{}, fmt.Errorf("humapi certificate request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return CertificateInfo{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return CertificateInfo{}, fmt.Errorf("humapi returned %d: %s", resp.StatusCode, string(body))
	}

	var wrapper certificateResponse
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return CertificateInfo{}, fmt.Errorf("decode certificate response: %w", err)
	}

	var info CertificateInfo
	if err := json.Unmarshal([]byte(wrapper.Info), &info); err != nil {
		return CertificateInfo{}, fmt.Errorf("decode certificate info: %w", err)
	}

	return info, nil
}

func (c *Client) GetHeartbeat(ctx context.Context, subsystem string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/heartbeat/"+subsystem, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("humapi heartbeat request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("humapi returned %d: %s", resp.StatusCode, string(body))
	}

	var wrapper heartbeatResponse
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return "", fmt.Errorf("decode heartbeat response: %w", err)
	}

	return wrapper.Message, nil
}

func IsOperational(message string) bool {
	return strings.Contains(message, "Operational")
}
