package helpers

import (
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordHashing(t *testing.T) {
	password := "supersecret"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if hash == "" || hash == password {
		t.Fatal("Invalid hash generated")
	}

	if err := VerifyPassword(password, hash); err != nil {
		t.Errorf("VerifyPassword failed for valid pair: %v", err)
	}

	if err := VerifyPassword("wrong", hash); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		t.Errorf("Expected MismatchedHashAndPassword, got: %v", err)
	}
}
