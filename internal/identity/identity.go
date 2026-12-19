// Package identity defines the storage representation of new internal IDs.
// External identifiers and filesystem version evidence retain their formats.
package identity

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"
)

// New returns a UUIDv7 with 48 timestamp bits and 74 random bits. IDs issued
// within a millisecond are unordered. Use an explicit sequence for ordering.
func New() ([16]byte, error) {
	return generate(time.Now(), rand.Reader)
}

func generate(at time.Time, entropy io.Reader) ([16]byte, error) {
	var id [16]byte
	ms := at.UnixMilli()
	if ms < 0 || ms >= 1<<48 || !time.UnixMilli(ms).Equal(at.Truncate(time.Millisecond)) {
		return id, errors.New("time outside UUIDv7 range")
	}
	binary.BigEndian.PutUint64(id[:8], uint64(ms)<<16)
	if _, err := io.ReadFull(entropy, id[6:]); err != nil {
		return [16]byte{}, err
	}
	id[6] = 0x70 | id[6]&0x0f
	id[8] = 0x80 | id[8]&0x3f
	return id, nil
}

func Valid(id [16]byte) bool { return id[6]>>4 == 7 && id[8]>>6 == 2 }

func Text(id [16]byte) string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}

// Recorded truncates to the same precision on both sides of a database
// commit. Keep source precision and exact filesystem versions separately.
func Recorded(t time.Time) (time.Time, error) {
	rounded := t.UTC().Truncate(time.Microsecond)
	if t.IsZero() || rounded.IsZero() || !time.UnixMicro(rounded.UnixMicro()).Equal(rounded) {
		return time.Time{}, errors.New("missing or out-of-range recorded time")
	}
	return rounded, nil
}
