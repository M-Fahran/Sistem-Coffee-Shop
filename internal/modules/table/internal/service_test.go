package internal

import (
	"encoding/hex"
	"testing"
)

func TestGenerateQRToken(t *testing.T) {
	a, err := generateQRToken()
	if err != nil {
		t.Fatalf("generateQRToken: %v", err)
	}
	if len(a) != qrTokenBytes*2 {
		t.Fatalf("token length = %d, want %d hex chars", len(a), qrTokenBytes*2)
	}
	if _, err := hex.DecodeString(a); err != nil {
		t.Fatalf("token is not hex: %v", err)
	}

	b, err := generateQRToken()
	if err != nil {
		t.Fatalf("generateQRToken: %v", err)
	}
	if a == b {
		t.Fatal("two generated QR tokens are identical; crypto/rand is not being read")
	}
}

func TestTableScope(t *testing.T) {
	if got, want := tableScope(7), "table:7"; got != want {
		t.Fatalf("tableScope(7) = %q, want %q", got, want)
	}
}
