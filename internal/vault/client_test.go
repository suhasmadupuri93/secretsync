package vault

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadSecret(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Vault-Token") != "test-token" {
			t.Errorf("expected token 'test-token', got '%s'", r.Header.Get("X-Vault-Token"))
		}

		resp := vaultResponse{
			Data: Secret{
				Data: map[string]interface{}{
					"api_key": "secret-value-123",
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token")
	secret, err := client.ReadSecret("secret/data/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if secret.Data["api_key"] != "secret-value-123" {
		t.Errorf("expected 'secret-value-123', got '%v'", secret.Data["api_key"])
	}
}

func TestReadSecretUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"errors":["permission denied"]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "bad-token")
	_, err := client.ReadSecret("secret/data/test")
	if err == nil {
		t.Fatal("expected error for unauthorized request")
	}
}
