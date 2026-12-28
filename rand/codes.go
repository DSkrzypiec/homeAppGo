package rand

import "crypto/rand"

const BaseCharsCount = 62

// AlphanumStr generates a cryptographically secure random alphanumeric string
// of the given length.
//
// This is used (among other things) to generate the JWT signing key, so it
// MUST rely on crypto/rand. A previous version used math/rand, whose global
// generator is seeded with a constant before Go 1.20 - that made the signing
// key fully predictable and allowed forging valid sessions.
func AlphanumStr(length int) string {
	chars := activationCodeChars()
	code := make([]byte, length)

	// Rejection sampling to avoid modulo bias: 256 is not a multiple of 62, so
	// byte values in the tail [maxUnbiased, 256) are discarded to keep every
	// character equally likely.
	const maxUnbiased = 256 - (256 % BaseCharsCount)
	buf := make([]byte, 1)
	for i := 0; i < length; {
		if _, err := rand.Read(buf); err != nil {
			// crypto/rand should never fail; if it does we have no secure
			// randomness and must not fall back to anything weaker.
			panic("rand: crypto/rand is unavailable: " + err.Error())
		}
		if buf[0] >= maxUnbiased {
			continue
		}
		code[i] = chars[buf[0]%BaseCharsCount]
		i++
	}

	return string(code)
}

func activationCodeChars() [BaseCharsCount]byte {
	return [...]byte{
		'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',

		'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n',
		'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',

		'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N',
		'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
	}
}
