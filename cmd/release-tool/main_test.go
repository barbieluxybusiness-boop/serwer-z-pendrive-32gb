package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestPinnedPublicKeyRejectsMissingOrMalformedKey(t *testing.T) {
	for _, key := range []string{"", "xyz", hex.EncodeToString(make([]byte, 12))} {
		if _, err := pinnedPublicKey(key); err == nil {
			t.Fatalf("pinnedPublicKey(%q) unexpectedly succeeded", key)
		}
	}
}

func TestEd25519ReleaseSignatureDetectsTampering(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	binary := []byte("trusted release")
	signature := ed25519.Sign(privateKey, binary)
	if !ed25519.Verify(publicKey, binary, signature) {
		t.Fatal("valid release signature rejected")
	}
	binary[0] ^= 0xff
	if ed25519.Verify(publicKey, binary, signature) {
		t.Fatal("tampered release signature accepted")
	}
}

func TestReleaseVerificationUsesPinnedKey(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	binary := []byte("owner-approved server")
	signature := ed25519.Sign(privateKey, binary)
	dir := t.TempDir()
	binaryPath := filepath.Join(dir, "server.exe")
	signaturePath := filepath.Join(dir, "server.exe.sig")
	if err := os.WriteFile(binaryPath, binary, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(signaturePath, []byte(base64.StdEncoding.EncodeToString(signature)), 0o600); err != nil {
		t.Fatal(err)
	}

	trustedReleasePublicKey = hex.EncodeToString(publicKey)
	if err := verifyRelease(binaryPath, signaturePath); err != nil {
		t.Fatalf("valid release was rejected: %v", err)
	}
	if err := os.WriteFile(binaryPath, []byte("modified server"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyRelease(binaryPath, signaturePath); err == nil {
		t.Fatal("modified release was accepted")
	}
}
