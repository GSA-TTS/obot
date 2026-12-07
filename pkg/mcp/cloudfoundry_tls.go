package mcp

import (
	"crypto/x509"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/obot-platform/obot/pkg/safehttp"
)

const (
	cfPlatformCADirectory = "/etc/cf-system-certificates"
)

func cloudFoundryTLSRoots(rawURL string, directory string) (map[string]*x509.CertPool, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" ||
		net.JoinHostPort(strings.ToLower(u.Hostname()), safehttp.PortForURL(u)) != cfSyntheticTLSHostPort {
		return nil, nil
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("load system TLS roots: %w", err)
	}
	files, err := filepath.Glob(filepath.Join(directory, "*.crt"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("platform TLS CA files unavailable")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("read platform TLS CA: %w", err)
		}
		if !roots.AppendCertsFromPEM(data) {
			return nil, fmt.Errorf("invalid platform TLS CA file")
		}
	}
	return map[string]*x509.CertPool{cfSyntheticTLSHostPort: roots}, nil
}

func (sm *SessionManager) serverTLSRoots(rawURL string) (map[string]*x509.CertPool, error) {
	if _, ok := sm.backend.(*cloudFoundryBackend); !ok {
		return nil, nil
	}
	return cloudFoundryTLSRoots(rawURL, cfPlatformCADirectory)
}
