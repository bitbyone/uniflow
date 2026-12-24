package core

// Tokens estimates how many tokens a model reads text as. Every model
// counts its own way; four bytes to a token is close for all of them, and
// whoever shows it says it is an estimate.
func Tokens(text string) int64 { return TokensOf(int64(len(text))) }

// TokensOf is Tokens of a text of so many bytes.
func TokensOf(bytes int64) int64 { return (bytes + 3) / 4 }
