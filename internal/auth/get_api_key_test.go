package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKeyValid(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey 12345")

	key, err := GetAPIKey(headers)
	if err != nil {
		t.Fatalf("errore imprevisto: %v", err)
	}
	if key != "12345" {
		t.Errorf("atteso '12345', ottenuto '%s'", key)
	}
}

func TestGetAPIKeyMissingHeader(t *testing.T) {
	headers := http.Header{}

	_, err := GetAPIKey(headers)
	if err == nil {
		t.Error("atteso un errore perché manca l'header Authorization, ma non c'è stato")
	}
}
