package vault

import (
	"strings"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	v := NewWithKey("unit-test-secret-passphrase")
	orig := "sk-ant-api03-super-secret-value-12345"
	enc, err := v.Encrypt(orig)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if !IsEncrypted(enc) {
		t.Fatalf("expected enc:v1: prefix, got %q", enc)
	}
	if enc == orig {
		t.Fatal("ciphertext must not equal plaintext")
	}
	// Idempotent encryption of already encrypted token
	enc2, err := v.Encrypt(enc)
	if err != nil || enc2 != enc {
		t.Fatalf("re-encrypting ciphertext should be idempotent")
	}
	dec, err := v.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if dec != orig {
		t.Fatalf("got %q want %q", dec, orig)
	}
}

func TestOpenPersistsMasterKey(t *testing.T) {
	dir := t.TempDir()
	v1, err := Open(dir)
	if err != nil {
		t.Fatalf("Open 1: %v", err)
	}
	enc, err := v1.Encrypt("hunter2")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := Open(dir)
	if err != nil {
		t.Fatalf("Open 2: %v", err)
	}
	dec, err := v2.Decrypt(enc)
	if err != nil || dec != "hunter2" {
		t.Fatalf("cross-open decrypt failed: %q err=%v", dec, err)
	}
}

func TestRedactSecrets(t *testing.T) {
	sample := "key=sk-ant-api03-abcdefgh12345 password: MySecretPassword123\n-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\nenc:v1:YWJjZGVm=="
	red := Redact(sample)
	for _, leak := range []string{"sk-ant-api03-abcdefgh12345", "MySecretPassword123", "AAAA", "enc:v1:YWJjZGVm=="} {
		if strings.Contains(red, leak) {
			t.Errorf("redacted text still contains %q: %s", leak, red)
		}
	}
}
