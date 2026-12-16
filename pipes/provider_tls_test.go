package pipes

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// The Pipes API client must verify the API host's certificate. Every call carries the
// user's token, so a host with an untrusted certificate must fail the call before any
// request, and so the token, reaches it.
func TestCreateClient_RejectsUntrustedCertificate(t *testing.T) {
	var requests atomic.Int32
	// httptest's TLS server uses a self-signed certificate that no system root trusts.
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	// Host and token are passed in the config, so no environment variable is read.
	// CreateClient keeps only the host and port of the URL and always uses https.
	client, diags := CreateClient(&Config{Token: "test-token-do-not-send", Host: server.URL}, nil)
	if client == nil || diags.HasError() {
		t.Fatalf("CreateClient failed: %v", diags)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _, err := client.Actors.Get(ctx).Execute()
	if err == nil {
		t.Fatal("expected an error for a host with an untrusted certificate, got none")
	}

	var certErr *tls.CertificateVerificationError
	if !errors.As(err, &certErr) {
		t.Fatalf("expected a certificate verification error, got: %v", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("the host received %d request(s); a failed certificate check must send none", got)
	}
}

// Nothing in the provider may set its own TLS configuration: the client uses Go's default
// HTTP client, which verifies certificates, and no setting can turn that off.
func TestCreateClient_UsesDefaultHTTPClient(t *testing.T) {
	client, diags := CreateClient(&Config{Token: "test-token", Host: "https://example.com"}, nil)
	if client == nil || diags.HasError() {
		t.Fatalf("CreateClient failed: %v", diags)
	}
	if got := client.GetConfig().HTTPClient; got != http.DefaultClient {
		t.Fatalf("expected the default HTTP client, got a custom one: %#v", got)
	}
}
