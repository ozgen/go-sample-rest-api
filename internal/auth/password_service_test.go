package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("password")
	if err != nil {
		t.Errorf("error hashing password: %v", err)
	}

	if hash == "" {
		t.Error("expected hash to be not empty")
	}

	if hash == "password" {
		t.Error("expected hash to be different from password")
	}
}

func TestComparePasswords(t *testing.T) {
	authenticator := NewAuthenticator()
	hash, err := authenticator.HashPassword("password")
	if err != nil {
		t.Errorf("error hashing password: %v", err)
	}

	if !authenticator.ComparePasswords(hash, []byte("password")) {
		t.Errorf("expected password to match hash")
	}
	if authenticator.ComparePasswords(hash, []byte("notpassword")) {
		t.Errorf("expected password to not match hash")
	}
}

func TestHashPasswordRejectsOverlongInput(t *testing.T) {
	hash, err := HashPassword(strings.Repeat("a", 73))
	require.ErrorIs(t, err, bcrypt.ErrPasswordTooLong)
	require.Empty(t, hash)
}
