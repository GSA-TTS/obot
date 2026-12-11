package mcp

import (
	"errors"
	"net/http"

	"github.com/obot-platform/mmmcp/component"
)

const (
	upstreamRejectionMessage = "Upstream MCP service rejected the request."
)

// UpstreamRejection retains the non-OAuth cause and safe configuration guidance.
// It never claims that a configured credential caused the rejection.
type UpstreamRejection struct {
	cause   error
	message string
}

func (e *UpstreamRejection) Error() string { return e.message }
func (e *UpstreamRejection) Unwrap() error { return e.cause }

// WithUpstreamRejectionContext annotates only plain 403s with trusted runtime
// configuration. User-owned or mixed header configuration gets neutral guidance.
func WithUpstreamRejectionContext(err error, cfg ServerConfig) error {
	var rejection *component.HTTPError
	if !errors.As(err, &rejection) || rejection.StatusCode != http.StatusForbidden {
		return err
	}
	message := upstreamRejectionMessage
	if cfg.HasFixedHeaders && len(cfg.PassthroughHeaderNames) == 0 {
		message += " Contact the server administrator to review upstream access and fixed server configuration."
	}
	return &UpstreamRejection{cause: err, message: message}
}

// UpstreamRejectionResponse returns safe public text, never the wrapped error.
func UpstreamRejectionResponse(err error) (string, bool) {
	var rejection *component.HTTPError
	if !errors.As(err, &rejection) || rejection.StatusCode != http.StatusForbidden {
		return "", false
	}
	if contextual, ok := errors.AsType[*UpstreamRejection](err); ok {
		return contextual.message, true
	}
	return upstreamRejectionMessage, true
}
