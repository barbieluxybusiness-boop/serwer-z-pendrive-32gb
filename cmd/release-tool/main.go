package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

var trustedReleasePublicKey = ""

func main() {
	if len(os.Args) < 2 {
		fatalf("usage: release-tool keygen|sign|verify [flags]")
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = runKeygen(os.Args[2:])
	case "sign":
		err = runSign(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q; use keygen, sign, or verify", os.Args[1])
	}
	if err != nil {
		fatalf("%v", err)
	}
}

func runKeygen(args []string) error {
	flags := flag.NewFlagSet("keygen", flag.ContinueOnError)
	privatePath := flags.String("private", "release-private.pem", "private signing key output (keep offline)")
	publicPath := flags.String("public", "release-public.hex", "public verification key output")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *privatePath == *publicPath {
		return errors.New("private and public key paths must differ")
	}
	if _, err := os.Stat(*privatePath); err == nil {
		return fmt.Errorf("refusing to overwrite existing private key %s", *privatePath)
	} else if !os.IsNotExist(err) {
		return err
	}
	if _, err := os.Stat(*publicPath); err == nil {
		return fmt.Errorf("refusing to overwrite existing public key %s", *publicPath)
	} else if !os.IsNotExist(err) {
		return err
	}

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate Ed25519 key: %w", err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("encode private key: %w", err)
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})
	if err := writeNewFile(*privatePath, privatePEM, 0o600); err != nil {
		return fmt.Errorf("write private key: %w", err)
	}
	publicHex := []byte(hex.EncodeToString(publicKey) + "\n")
	if err := writeNewFile(*publicPath, publicHex, 0o644); err != nil {
		_ = os.Remove(*privatePath)
		return fmt.Errorf("write public key: %w", err)
	}
	fmt.Printf("Created Ed25519 release keypair.\nPrivate key: %s (keep offline; never commit or put on USB)\nPublic key: %s\n", *privatePath, *publicPath)
	fmt.Printf("Pin this public key in the release verifier build: %s\n", hex.EncodeToString(publicKey))
	return nil
}

func runSign(args []string) error {
	flags := flag.NewFlagSet("sign", flag.ContinueOnError)
	privatePath := flags.String("private", "", "Ed25519 PKCS#8 private key")
	binaryPath := flags.String("binary", "", "release binary to sign")
	signaturePath := flags.String("signature", "", "detached signature output")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *privatePath == "" || *binaryPath == "" || *signaturePath == "" {
		return errors.New("sign requires -private, -binary, and -signature")
	}
	privateKey, err := readPrivateKey(*privatePath)
	if err != nil {
		return err
	}
	binary, err := os.ReadFile(*binaryPath)
	if err != nil {
		return fmt.Errorf("read release binary: %w", err)
	}
	signature := ed25519.Sign(privateKey, binary)
	encoded := []byte(base64.StdEncoding.EncodeToString(signature) + "\n")
	if err := writeNewFile(*signaturePath, encoded, 0o644); err != nil {
		return fmt.Errorf("write detached signature: %w", err)
	}
	fmt.Printf("Signed %s\nSignature: %s\n", filepath.Base(*binaryPath), *signaturePath)
	return nil
}

func runVerify(args []string) error {
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	binaryPath := flags.String("binary", "", "release binary to verify")
	signaturePath := flags.String("signature", "", "detached base64 signature")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *binaryPath == "" || *signaturePath == "" {
		return errors.New("verify requires -binary and -signature")
	}
	if err := verifyRelease(*binaryPath, *signaturePath); err != nil {
		return err
	}
	fmt.Printf("Verified signature for %s\n", filepath.Base(*binaryPath))
	return nil
}

func verifyRelease(binaryPath, signaturePath string) error {
	publicKey, err := pinnedPublicKey(trustedReleasePublicKey)
	if err != nil {
		return err
	}
	binary, err := os.ReadFile(binaryPath)
	if err != nil {
		return fmt.Errorf("read release binary: %w", err)
	}
	signatureText, err := os.ReadFile(signaturePath)
	if err != nil {
		return fmt.Errorf("read release signature: %w", err)
	}
	signature, err := base64.StdEncoding.DecodeString(string(bytesTrimSpace(signatureText)))
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}
	if len(signature) != ed25519.SignatureSize || !ed25519.Verify(publicKey, binary, signature) {
		return errors.New("release signature is invalid")
	}
	return nil
}

func readPrivateKey(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, errors.New("private key must be unencrypted PKCS#8 PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	privateKey, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("private key must use Ed25519")
	}
	return privateKey, nil
}

func pinnedPublicKey(encoded string) (ed25519.PublicKey, error) {
	raw, err := hex.DecodeString(encoded)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("release verifier has no valid pinned public key; rebuild with -X main.trustedReleasePublicKey=<64-character-hex>")
	}
	return ed25519.PublicKey(raw), nil
}

func writeNewFile(path string, content []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

func bytesTrimSpace(raw []byte) []byte {
	start, end := 0, len(raw)
	for start < end && (raw[start] == ' ' || raw[start] == '\n' || raw[start] == '\r' || raw[start] == '\t') {
		start++
	}
	for end > start && (raw[end-1] == ' ' || raw[end-1] == '\n' || raw[end-1] == '\r' || raw[end-1] == '\t') {
		end--
	}
	return raw[start:end]
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}
