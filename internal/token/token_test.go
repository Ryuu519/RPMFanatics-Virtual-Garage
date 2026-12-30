package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "a-test-secret-that-is-long-enough-1234567890"

func TestGenerateAndParse(t *testing.T) {
	m := NewManager(testSecret, time.Hour)

	tokenString, err := m.Generate(42, "admin")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	claims, err := m.Parse(tokenString)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Role != "admin" {
		t.Errorf("Role = %q, want %q", claims.Role, "admin")
	}
}

func TestParseRejectsBadTokens(t *testing.T) {
	m := NewManager(testSecret, time.Hour)

	otherManager := NewManager("a-completely-different-secret-0987654321", time.Hour)
	signedWithOtherSecret, _ := otherManager.Generate(1, "member")

	expiredManager := NewManager(testSecret, -time.Minute)
	expired, _ := expiredManager.Generate(1, "member")

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		UserID: 1,
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("could not build unsigned token: %v", err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"empty string", ""},
		{"garbage", "not-a-token"},
		{"signed with a different secret", signedWithOtherSecret},
		{"expired token", expired},
		{"unsigned token (alg none)", unsigned},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := m.Parse(tt.token); err == nil {
				t.Errorf("Parse() should have rejected this token")
			}
		})
	}
}
