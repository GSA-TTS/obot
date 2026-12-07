package mcp

import (
	"encoding/pem"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCloudFoundryTLSRootsScope(t *testing.T) {
	for _, rawURL := range []string{
		"http://" + cfSyntheticTLSHostPort + "/mcp",
		"https://other.apps.internal:61443/mcp",
		"https://cg12-test-receiver.apps.internal:8080/mcp",
		"https://example.com/mcp",
	} {
		roots, err := cloudFoundryTLSRoots(rawURL, "missing-directory")
		require.NoError(t, err)
		require.Nil(t, roots)
	}
}

func TestCloudFoundryTLSRootsLoadAndErrors(t *testing.T) {
	const endpoint = "https://" + cfSyntheticTLSHostPort + "/mcp"
	directory := t.TempDir()
	_, err := cloudFoundryTLSRoots(endpoint, directory)
	require.ErrorContains(t, err, "unavailable")
	file := filepath.Join(directory, "trusted-ca.crt")
	require.NoError(t, os.WriteFile(file, []byte("invalid"), 0600))
	_, err = cloudFoundryTLSRoots(endpoint, directory)
	require.ErrorContains(t, err, "invalid")
	server := httptest.NewTLSServer(nil)
	defer server.Close()
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	require.NoError(t, os.WriteFile(file, certificate, 0600))
	roots, err := cloudFoundryTLSRoots(endpoint, directory)
	require.NoError(t, err)
	require.Contains(t, roots, cfSyntheticTLSHostPort)
}
