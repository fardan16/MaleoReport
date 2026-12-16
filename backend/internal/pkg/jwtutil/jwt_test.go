package jwtutil

import (
	"testing"
	"time"
)

func TestGenerateAndVerify(t *testing.T) {
	mgr := NewManager("test-secret", time.Hour)

	token, err := mgr.Generate(42, "warga@maleoreport.id", "warga")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := mgr.Verify(token)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}

	if claims.UserID != 42 || claims.Email != "warga@maleoreport.id" || claims.Role != "warga" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
