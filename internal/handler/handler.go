package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/starfederation/datastar-go/datastar"
	"github.com/thenlights/cert_web/components"
	"github.com/thenlights/cert_web/internal/humapi"
	"github.com/thenlights/cert_web/pages"
)

type Handler struct {
	api *humapi.Client
}

func New(api *humapi.Client) *Handler {
	return &Handler{api: api}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	pages.Home().Render(r.Context(), w)
}

type searchSignals struct {
	Domain string `json:"domain"`
}

func (h *Handler) SearchCertificate(w http.ResponseWriter, r *http.Request) {
	var signals searchSignals
	if err := datastar.ReadSignals(r, &signals); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	domain := strings.TrimSpace(signals.Domain)
	if domain == "" {
		http.Error(w, "domain is required", http.StatusBadRequest)
		return
	}

	sse := datastar.NewSSE(w, r)
	ctx := r.Context()

	loadingID := uniqueID("loading", domain)
	if html, err := render(ctx, components.LoadingCard(loadingID, domain)); err == nil {
		sse.PatchElements(html, datastar.WithModeAppend(), datastar.WithSelector("#results"))
	}

	info, err := h.api.GetCertificate(ctx, domain)
	if err != nil {
		log.Printf("certificate lookup %q: %v", domain, err)
		sse.RemoveElement("#" + loadingID)

		cardID := uniqueID("cert-error", domain)
		msg := "Unable to retrieve the certificate. Check the domain and try again."
		if html, renderErr := render(ctx, components.ErrorCard(cardID, domain, msg)); renderErr == nil {
			sse.PatchElements(html, datastar.WithModeAppend(), datastar.WithSelector("#results"))
		}
		return
	}

	sse.RemoveElement("#" + loadingID)
	cardID := uniqueID("cert", domain)
	if html, err := render(ctx, components.CertCard(cardID, info)); err == nil {
		sse.PatchElements(html, datastar.WithModeAppend(), datastar.WithSelector("#results"))
	}
}

func (h *Handler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)

	message, err := h.api.GetHeartbeat(r.Context(), "server")
	connected := err == nil && humapi.IsOperational(message)

	if html, renderErr := render(r.Context(), components.StatusIndicator(connected)); renderErr == nil {
		sse.PatchElements(html)
	}
}

func render(ctx context.Context, c templ.Component) (string, error) {
	var buf bytes.Buffer
	if err := c.Render(ctx, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func uniqueID(prefix, domain string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s-%s-%d", prefix, domain, time.Now().UnixNano())))
	return prefix + "-" + hex.EncodeToString(sum[:6])
}
