package threads_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

func TestALongTextIsCutBetweenLetters(t *testing.T) {
	for _, pad := range []string{"", "x"} {
		b := threads.EventData(map[string]any{"text": pad + strings.Repeat("ř", 100_000)})
		if !utf8.Valid(b) || strings.ContainsRune(string(b), utf8.RuneError) || strings.Contains(string(b), `�`) {
			t.Fatalf("cut inside a letter: …%s", b[len(b)-20:])
		}
	}
}
