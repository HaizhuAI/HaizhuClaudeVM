package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const encPrefix = "enc:v1:"

// Vault provides AES-256-GCM authenticated encryption for locally stored
// secrets (SSH passwords, private keys, proxy credentials, API tokens).
type Vault struct {
	key []byte
}

// Open loads or generates a 32-byte AES-256 master key.
// If HAIZHU_MASTER_KEY is set, its SHA-256 digest is used instead of a key file.
func Open(dataDir string) (*Vault, error) {
	if envKey := strings.TrimSpace(os.Getenv("HAIZHU_MASTER_KEY")); envKey != "" {
		sum := sha256.Sum256([]byte(envKey))
		return &Vault{key: sum[:]}, nil
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	keyPath := filepath.Join(dataDir, "master.key")
	raw, err := os.ReadFile(keyPath)
	if err == nil {
		decoded, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
		if decErr == nil && len(decoded) == 32 {
			return &Vault{key: decoded}, nil
		}
		return nil, errors.New("corrupted master.key: expected 32-byte base64 key")
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read master.key: %w", err)
	}

	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("generate master key: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(key) + "\n"
	if err := os.WriteFile(keyPath, []byte(encoded), 0o600); err != nil {
		return nil, fmt.Errorf("write master.key: %w", err)
	}
	return &Vault{key: key}, nil
}

// NewWithKey creates an in-memory vault from a passphrase (useful for tests).
func NewWithKey(passphrase string) *Vault {
	sum := sha256.Sum256([]byte(passphrase))
	return &Vault{key: sum[:]}
}

// Encrypt encrypts plaintext into an "enc:v1:<base64>" token.
// Empty strings and already-encrypted tokens pass through unchanged.
func (v *Vault) Encrypt(plaintext string) (string, error) {
	if plaintext == "" || strings.HasPrefix(plaintext, encPrefix) {
		return plaintext, nil
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return encPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt decrypts an "enc:v1:<base64>" token back into plaintext.
// Plaintext inputs without the prefix are returned as-is for migration safety.
func (v *Vault) Decrypt(value string) (string, error) {
	if value == "" || !strings.HasPrefix(value, encPrefix) {
		return value, nil
	}
	payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, encPrefix))
	if err != nil {
		return "", fmt.Errorf("decode encrypted payload: %w", err)
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(payload) < ns {
		return "", errors.New("encrypted payload truncated")
	}
	plain, err := gcm.Open(nil, payload[:ns], payload[ns:], nil)
	if err != nil {
		return "", fmt.Errorf("decrypt payload: %w", err)
	}
	return string(plain), nil
}

// IsEncrypted reports whether a value uses the vault envelope format.
func IsEncrypted(value string) bool {
	return strings.HasPrefix(value, encPrefix)
}

// Mask returns a redacted placeholder preserving only minimal shape.
func Mask(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 6 {
		return "••••••"
	}
	return secret[:2] + "••••" + secret[len(secret)-2:]
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(sk-ant-[a-z0-9_-]{8,})`),
	regexp.MustCompile(`(?i)(sk-[a-z0-9_-]{16,})`),
	regexp.MustCompile(`(?i)(gh[pousr]_[A-Za-z0-9_]{16,})`),
	regexp.MustCompile(`(?i)(Bearer\s+[A-Za-z0-9._~+/=-]{12,})`),
	regexp.MustCompile(`(?i)((?:password|passwd|secret|token|api_key|private_key|passphrase|uuid)["']?\s*[:=]\s*["']?)([^\s"',;}{]+)`),
	regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`enc:v1:[A-Za-z0-9+/=]+`),
}

// Redact strips known secrets, API keys, private keys, and vault envelopes from text.
func Redact(input string) string {
	out := input
	for _, re := range secretPatterns {
		if re.NumSubexp() == 2 {
			out = re.ReplaceAllString(out, `${1}[REDACTED]`)
		} else {
			out = re.ReplaceAllString(out, `[REDACTED]`)
		}
	}
	return out
}
