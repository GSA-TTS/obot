package mcp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServerTLSRootsExternalClientsUnaffected(t *testing.T) {
	manager := &SessionManager{backend: &cloudFoundryBackend{}}
	roots, err := manager.serverTLSRoots("https://example.com/mcp")
	require.NoError(t, err)
	require.Nil(t, roots)
}
