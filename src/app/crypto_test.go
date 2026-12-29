package app

import (
	"strings"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plain := "Dear recipient,\n\nThe launch code is 4517.\n\nXO"
	sealed, err := EncryptNote(plain, "correct horse")
	if err != nil {
		t.Fatalf("EncryptNote: %v", err)
	}
	if !IsSealedNote(sealed) {
		t.Fatal("sealed body not marked")
	}
	if strings.Contains(sealed, "4517") {
		t.Fatal("plaintext leaked into sealed body")
	}
	got, err := DecryptNote(sealed, "correct horse")
	if err != nil {
		t.Fatalf("DecryptNote: %v", err)
	}
	if got != plain {
		t.Fatalf("round trip mismatch: %q", got)
	}
}

func TestDecryptWrongPassword(t *testing.T) {
	sealed, err := EncryptNote("top secret", "right-password")
	if err != nil {
		t.Fatalf("EncryptNote: %v", err)
	}
	if _, err := DecryptNote(sealed, "wrong-password"); err == nil {
		t.Fatal("expected error for wrong password")
	}
}

func TestDecryptRawPassthrough(t *testing.T) {
	got, err := DecryptNote("just raw text", "")
	if err != nil || got != "just raw text" {
		t.Fatalf("raw passthrough failed: %q %v", got, err)
	}
}

func TestEncryptRequiresPassword(t *testing.T) {
	if _, err := EncryptNote("text", ""); err == nil {
		t.Fatal("expected error sealing with empty password")
	}
}

func TestSealIsSaltedAndRandom(t *testing.T) {
	a, _ := EncryptNote("same text", "same password")
	b, _ := EncryptNote("same text", "same password")
	if a == b {
		t.Fatal("two sealings of the same input produced identical blobs (missing salt/nonce randomness)")
	}
}