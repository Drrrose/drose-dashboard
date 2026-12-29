package telda

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	// ErrInvalidEncryptionKey indicates TELDA_TOKEN_ENCRYPTION_KEY is missing or not 32-byte hex.
	ErrInvalidEncryptionKey = errors.New("TELDA_TOKEN_ENCRYPTION_KEY must be a 64-character hex string (32 bytes)")
	// ErrCorruptTokenFile indicates the encrypted token file could not be authenticated/decoded.
	ErrCorruptTokenFile = errors.New("stored Telda token file could not be decrypted")
)

// TokenSet holds OAuth tokens for Telda MCP. Never serialize directly into API responses or logs.
type TokenSet struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	TokenType    string    `json:"token_type,omitempty"`
	Scope        string    `json:"scope,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitempty"`
}

// Expired reports whether the access token is expired or within the skew window.
func (t TokenSet) Expired(now time.Time, skew time.Duration) bool {
	if t.ExpiresAt.IsZero() {
		return false
	}
	return now.Add(skew).After(t.ExpiresAt)
}

// TokenStore persists and retrieves encrypted Telda OAuth tokens.
type TokenStore interface {
	Load() (TokenSet, bool, error)
	Save(TokenSet) error
	Clear() error
}

// EncryptedFileTokenStore stores TokenSet encrypted with AES-256-GCM.
type EncryptedFileTokenStore struct {
	mu   sync.RWMutex
	path string
	key  []byte
}

// ParseEncryptionKeyHex decodes a 64-character hex key into 32 bytes for AES-256-GCM.
func ParseEncryptionKeyHex(hexKey string) ([]byte, error) {
	s := strings.TrimSpace(hexKey)
	if len(s) != 64 {
		return nil, ErrInvalidEncryptionKey
	}
	key := make([]byte, 32)
	for i := 0; i < 32; i++ {
		hi, ok1 := fromHex(s[2*i])
		lo, ok2 := fromHex(s[2*i+1])
		if !ok1 || !ok2 {
			return nil, ErrInvalidEncryptionKey
		}
		key[i] = (hi << 4) | lo
	}
	return key, nil
}

func fromHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}

// NewEncryptedFileTokenStore creates an AES-256-GCM file-backed token store.
func NewEncryptedFileTokenStore(path string, keyHex string) (*EncryptedFileTokenStore, error) {
	key, err := ParseEncryptionKeyHex(keyHex)
	if err != nil {
		return nil, err
	}
	return &EncryptedFileTokenStore{
		path: path,
		key:  key,
	}, nil
}

// Save encrypts and atomically writes the token set with 0600 permissions.
func (s *EncryptedFileTokenStore) Save(tok TokenSet) error {
	plain, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	sealed := gcm.Seal(nonce, nonce, plain, nil)

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, sealed, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Load reads and decrypts the token set, returning ok=false when no file exists yet.
func (s *EncryptedFileTokenStore) Load() (TokenSet, bool, error) {
	s.mu.RLock()
	sealed, err := os.ReadFile(s.path)
	s.mu.RUnlock()
	if err != nil {
		if os.IsNotExist(err) {
			return TokenSet{}, false, nil
		}
		return TokenSet{}, false, err
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return TokenSet{}, false, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return TokenSet{}, false, err
	}
	ns := gcm.NonceSize()
	if len(sealed) < ns {
		return TokenSet{}, false, ErrCorruptTokenFile
	}
	plain, err := gcm.Open(nil, sealed[:ns], sealed[ns:], nil)
	if err != nil {
		return TokenSet{}, false, fmt.Errorf("%w", ErrCorruptTokenFile)
	}
	var tok TokenSet
	if err := json.Unmarshal(plain, &tok); err != nil {
		return TokenSet{}, false, ErrCorruptTokenFile
	}
	return tok, true, nil
}

// Clear removes the encrypted token file from disk.
func (s *EncryptedFileTokenStore) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
