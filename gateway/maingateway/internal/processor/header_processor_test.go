package processor

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

func TestBuildMetadataProcessorAutoDerivesUserID(t *testing.T) {
	secret := "shared-access-secret-change-me"
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId":    42,
		"tokenType": "access",
		"iat":       time.Now().Unix(),
		"exp":       time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	header := make(http.Header)
	header.Set("Authorization", "Bearer "+signed)

	values := BuildMetadataProcessor(secret)(header)
	if len(values) != 2 {
		t.Fatalf("expected 2 metadata values, got %d: %v", len(values), values)
	}
	if values[0] != "authorization:Bearer "+signed {
		t.Fatalf("unexpected authorization metadata: %v", values[0])
	}
	if values[1] != "x-user-id:42" {
		t.Fatalf("unexpected x-user-id metadata: %v", values[1])
	}
}

func TestBuildMetadataProcessorPrefersExplicitUserIDHeader(t *testing.T) {
	header := make(http.Header)
	header.Set("Authorization", "Bearer demo")
	header.Set("X-User-Id", "99")

	values := BuildMetadataProcessor("shared-access-secret-change-me")(header)
	if len(values) != 2 {
		t.Fatalf("expected 2 metadata values, got %d: %v", len(values), values)
	}
	if values[1] != "x-user-id:99" {
		t.Fatalf("unexpected x-user-id metadata: %v", values[1])
	}
}

func TestBuildMetadataProcessorWithSecretProvider(t *testing.T) {
	secret := &atomic.Value{}
	secret.Store("secret-a")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": 7,
		"iat":    time.Now().Unix(),
		"exp":    time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte("secret-a"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	header := make(http.Header)
	header.Set("Authorization", "Bearer "+signed)

	values := BuildMetadataProcessorWithSecretProvider(func() string {
		v, _ := secret.Load().(string)
		return v
	})(header)
	if len(values) != 2 || values[1] != "x-user-id:7" {
		t.Fatalf("expected x-user-id from secret provider, got: %v", values)
	}

	secret.Store("secret-b")
	values = BuildMetadataProcessorWithSecretProvider(func() string {
		v, _ := secret.Load().(string)
		return v
	})(header)
	if len(values) != 1 {
		t.Fatalf("expected metadata without derived x-user-id after secret change, got: %v", values)
	}
}
