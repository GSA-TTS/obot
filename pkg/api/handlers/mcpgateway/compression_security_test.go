package mcpgateway

import (
	"bytes"
	"io"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

// These are compatibility/error-path checks for decoder-backed SSE bodies, not
// exact-CVE regressions. The gateway's explicit wire decoder remains gzip-only.
func TestCG28CompressionAuditBodyCompatibility(t *testing.T) {
	for _, encoding := range []string{"br", "zstd"} {
		t.Run(encoding, func(t *testing.T) {
			payload := []byte("data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{}}\n\n")
			decoded := cg28CompressionReader(t, encoding, cg28Compress(t, encoding, payload))
			body := newAuditSSEBody(decoded, nil, 200)
			got, err := io.ReadAll(body)
			if err != nil || !bytes.Equal(got, payload) {
				t.Fatalf("decoder-backed audit body failed: %v", err)
			}
			if err := body.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCG28CompressionHookBodyRejectsMalformedInput(t *testing.T) {
	for _, encoding := range []string{"br", "zstd"} {
		t.Run(encoding, func(t *testing.T) {
			// Deliberately invalid stream headers, not a vulnerability exploit.
			decoded := cg28CompressionReader(t, encoding, bytes.Repeat([]byte{0xff}, 16))
			body := newHookSSEBody(decoded, nil)
			if _, err := io.ReadAll(body); err == nil {
				t.Fatal("malformed compressed input unexpectedly succeeded")
			}
			if err := body.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCG28CompressionDoesNotExpandGatewayWireSupport(t *testing.T) {
	for _, encoding := range []string{"br", "zstd"} {
		body := io.NopCloser(bytes.NewReader(nil))
		_, _, err := decodeMCPHookBody(body, encoding)
		if err == nil {
			t.Fatal("gateway must still reject unsupported wire encoding")
		}
		if err := body.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func cg28Compress(t *testing.T, encoding string, payload []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	var writer io.WriteCloser
	if encoding == "br" {
		writer = brotli.NewWriter(&out)
	} else {
		encoder, err := zstd.NewWriter(&out, zstd.WithEncoderConcurrency(1))
		if err != nil {
			t.Fatal(err)
		}
		writer = encoder
	}
	if _, err := writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func cg28CompressionReader(t *testing.T, encoding string, input []byte) io.ReadCloser {
	t.Helper()
	if encoding == "br" {
		return io.NopCloser(brotli.NewReader(bytes.NewReader(input)))
	}
	decoder, err := zstd.NewReader(bytes.NewReader(input), zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	return decoder.IOReadCloser()
}
