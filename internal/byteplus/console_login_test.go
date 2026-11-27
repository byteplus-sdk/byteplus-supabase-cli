package byteplus

import (
	"crypto/tls"
	"net/http"
	"testing"
)

func TestNewConsoleOAuthClientUsesTLS12(t *testing.T) {
	client := newConsoleOAuthClient(DefaultConsoleEndpoint)
	transport, ok := client.httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("OAuth client transport type = %T, want *http.Transport", client.httpClient.Transport)
	}
	if transport.TLSClientConfig == nil {
		t.Fatal("OAuth client TLS config is nil")
	}
	if transport.TLSClientConfig.MinVersion != tls.VersionTLS12 {
		t.Fatalf("OAuth client minimum TLS version = %x, want TLS 1.2", transport.TLSClientConfig.MinVersion)
	}
	if transport.TLSClientConfig.MaxVersion != tls.VersionTLS12 {
		t.Fatalf("OAuth client maximum TLS version = %x, want TLS 1.2", transport.TLSClientConfig.MaxVersion)
	}
}
