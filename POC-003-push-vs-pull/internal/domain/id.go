package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// NewID sinh UUID version 4 (RFC 4122) bằng crypto/rand.
// Tự viết để giữ dependency tối thiểu (kế thừa Decision 7).
func NewID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122

	var dst [32]byte
	hex.Encode(dst[:], b[:])

	return fmt.Sprintf("%s-%s-%s-%s-%s",
		dst[0:8], dst[8:12], dst[12:16], dst[16:20], dst[20:32]), nil
}
