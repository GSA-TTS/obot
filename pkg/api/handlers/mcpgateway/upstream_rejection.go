package mcpgateway

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/obot-platform/mmmcp/component"
	"github.com/obot-platform/obot/pkg/mcp"
)

// compositeDiscoveryErrorResponse deliberately uses neutral guidance: component
// display names can collide and cannot establish fixed credential ownership.
func compositeDiscoveryErrorResponse(w http.ResponseWriter, _ *http.Request, err error) bool {
	message, rejected := mcp.UpstreamRejectionResponse(err)
	if !rejected {
		return false
	}
	w.Header().Del("WWW-Authenticate")
	http.Error(w, message, http.StatusBadGateway)
	return true
}

// Keep the internal component's 403 so mmmcp can classify it. The external
// gateway returns 502 instead. Neither hop relays an untrusted response body.
func rewriteUpstreamRejectionResponse(resp *http.Response, cfg mcp.ServerConfig, internal bool) {
	if resp.StatusCode != http.StatusForbidden || len(component.AuthorizationChallenges(resp)) != 0 {
		return
	}
	err := mcp.WithUpstreamRejectionContext(&component.HTTPError{StatusCode: resp.StatusCode}, cfg)
	message, _ := mcp.UpstreamRejectionResponse(err)
	_ = resp.Body.Close()
	resp.Header = make(http.Header)
	resp.Header.Set("Content-Type", "text/plain; charset=utf-8")
	resp.Header.Set("X-Content-Type-Options", "nosniff")
	resp.Body = io.NopCloser(strings.NewReader(message + "\n"))
	resp.ContentLength = int64(len(message) + 1)
	resp.Header.Set("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	resp.TransferEncoding = nil
	resp.Trailer = nil
	if !internal {
		resp.StatusCode = http.StatusBadGateway
		resp.Status = "502 Bad Gateway"
	}
}
