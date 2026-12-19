package files

import (
	"context"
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
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
)

// The tokens handed out to the workers are kept in tokens.yaml with their
// values encrypted by a key of their own, token.key, made at the first
// token: the file alone - a backup, a paste - shows none of them. Both
// are readable by the user alone.
const (
	tokensFile = "tokens.yaml"
	keyFile    = "token.key"
	sealed     = "v1:"
)

func (s *Store) ListTokens(ctx context.Context) ([]fleet.Token, error) {
	defer s.lock(ctx)()
	return s.loadTokens()
}

func (s *Store) loadTokens() ([]fleet.Token, error) {
	ts, err := load[[]fleet.Token](s, tokensFile)
	if err != nil || len(ts) == 0 {
		return ts, err
	}
	aead, err := s.cipher(false)
	if err != nil {
		return nil, err
	}
	for i := range ts {
		if ts[i].Value, err = open(aead, ts[i].Value); err != nil {
			return nil, fmt.Errorf("%s: the %s token: %w", filepath.Join(s.dir, tokensFile), ts[i].Key(), err)
		}
	}
	return ts, nil
}

func (s *Store) saveTokens(ts []fleet.Token) error {
	aead, err := s.cipher(true)
	if err != nil {
		return err
	}
	out := make([]fleet.Token, len(ts))
	for i, t := range ts {
		t.Value = seal(aead, t.Value)
		out[i] = t
	}
	slices.SortFunc(out, func(a, b fleet.Token) int { return strings.Compare(a.Key(), b.Key()) })
	return save(s, tokensFile, out)
}

func (s *Store) PutToken(ctx context.Context, t fleet.Token) error {
	defer s.lock(ctx)()
	ts, err := s.loadTokens()
	if err != nil {
		return err
	}
	return s.saveTokens(upsert(ts, t, func(x fleet.Token) bool { return x.Key() == t.Key() }))
}

func (s *Store) DeleteToken(ctx context.Context, t protocol.Token) error {
	defer s.lock(ctx)()
	ts, err := s.loadTokens()
	if err != nil {
		return err
	}
	return s.saveTokens(slices.DeleteFunc(ts, func(x fleet.Token) bool { return x.Key() == t.Key() }))
}

// cipher is AES-GCM with the tokens' key, made when there is none and
// create says so.
func (s *Store) cipher(create bool) (cipher.AEAD, error) {
	path := filepath.Join(s.dir, keyFile)
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) && create {
		key := hex.EncodeToString(random(32))
		if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
			return nil, err
		}
		b, err = []byte(key), nil
	}
	if err != nil {
		return nil, fmt.Errorf("the tokens' key: %w", err)
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("%s is not a key uniflow made", path)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func seal(aead cipher.AEAD, value string) string {
	nonce := random(aead.NonceSize())
	return sealed + base64.StdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(value), nil))
}

func open(aead cipher.AEAD, value string) (string, error) {
	raw, ok := strings.CutPrefix(value, sealed)
	if !ok {
		return "", errors.New("not encrypted by uniflow")
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(b) < aead.NonceSize() {
		return "", errors.New("not encrypted by uniflow")
	}
	plain, err := aead.Open(nil, b[:aead.NonceSize()], b[aead.NonceSize():], nil)
	if err != nil {
		return "", errors.New("token.key does not open it")
	}
	return string(plain), nil
}

func random(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}
