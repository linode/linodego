package linodego

import (
	"crypto/rand"
	"fmt"
)

// UUID bit-layout constants (RFC 4122 section 4.1.1 and 4.1.2).
const (
	uuidVersionMask    byte = 0x0f
	uuidVersion4       byte = 0x40
	uuidVariantMask    byte = 0x3f
	uuidVariantRFC4122 byte = 0x80
)

// NewIdempotencyKey returns a random UUID v4 for use as an Idempotency-Key.
//
// Generate the key once for a logical request and reuse it on every retry of that
// request. Reusing the key lets the API return the original result instead of
// performing the operation again.
func NewIdempotencyKey() string {
	var b [16]byte

	// crypto/rand.Read does not return an error on supported platforms; treat a failure as fatal.
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("linodego: failed to generate idempotency key: %v", err))
	}

	b[6] = (b[6] & uuidVersionMask) | uuidVersion4
	b[8] = (b[8] & uuidVariantMask) | uuidVariantRFC4122

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
