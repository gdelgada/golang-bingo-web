package rooms

import (
	"crypto/rand"
	"strings"
)

const (
	codeLength = 6
	// 32 symbols without 0/O or 1/I, which are easily confused when read aloud
	codeSymbols = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// newCode returns a random room code.
func newCode() string {
	var random [codeLength]byte
	rand.Read(random[:]) // Never fails
	code := make([]byte, codeLength)
	for i, b := range random {
		// 256 is a multiple of the 32 symbols, so the modulo adds no bias
		code[i] = codeSymbols[int(b)%len(codeSymbols)]
	}
	return string(code)
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}
