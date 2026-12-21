// Package sealed encrypts the secrets uniflow keeps in its database - the
// workers' tokens, Slack's - with a key of their own beside the
// bootstrap file, token.key: a dump or a backup of the database shows
// none of them. The key is readable by the user alone.
package sealed

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// KeyFile is the key's file in the configuration directory.
const KeyFile = "token.key"

const prefix = "v1:"

// Box seals and opens values with one key.
type Box struct{ aead cipher.AEAD }

// Load reads the directory's key, made when there is none.
func Load(dir string) (*Box, error) {
	path := filepath.Join(dir, KeyFile)
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		key := hex.EncodeToString(random(32))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
			return nil, err
		}
		b, err = []byte(key), nil
	}
	if err != nil {
		return nil, fmt.Errorf("the secrets' key: %w", err)
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("%s is not a key uniflow made", path)
	}
	return New(key)
}

// New is a box of a 32 byte key.
func New(key []byte) (*Box, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal encrypts a value; nothing stays nothing.
func (b *Box) Seal(value string) string {
	if value == "" {
		return ""
	}
	nonce := random(b.aead.NonceSize())
	return prefix + base64.StdEncoding.EncodeToString(b.aead.Seal(nonce, nonce, []byte(value), nil))
}

// Open decrypts a value Seal made.
func (b *Box) Open(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	raw, ok := strings.CutPrefix(value, prefix)
	if !ok {
		return "", errors.New("not encrypted by uniflow")
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(data) < b.aead.NonceSize() {
		return "", errors.New("not encrypted by uniflow")
	}
	n := b.aead.NonceSize()
	plain, err := b.aead.Open(nil, data[:n], data[n:], nil)
	if err != nil {
		return "", errors.New(KeyFile + " does not open it")
	}
	return string(plain), nil
}

func random(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}
