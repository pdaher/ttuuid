// Package ttuuid generates timestamped and typed UUIDs, encoded as lowercase
// ULID strings. A ttuuid is a ULID whose 80 random bits also carry a 16-bit type
// ID: bit i of the type ID (most significant first) is the middle bit of the
// i-th of the 16 base32 characters of the ULID's random part, so a type bit is
// set exactly when that character has the value 4 (0b00100) set.
//
// The layout is part of every stored ID: never change it.
package ttuuid

import (
	"crypto/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/oklog/ulid/v2"
)

// The default entropy source. ulid.MonotonicEntropy is not safe for concurrent
// use, and callers generate IDs concurrently, so it is locked.
var defaultEntropySource = &ulid.LockedMonotonicReader{
	MonotonicReader: ulid.Monotonic(rand.Reader, 0),
}

// MustNew returns a new random timestamped and typed UUID with a given time t and a typeId.
func MustNew(t time.Time, typeId uint16) uuid.UUID {
	ulid_ := ulid.MustNew(ulid.Timestamp(t), defaultEntropySource)
	bytes, _ := ulid_.MarshalBinary()
	setTypeId(&bytes, typeId)
	return uuid.UUID(bytes)
}

// Parses from ULID encoded string to UUID
func Parse(s string) (uuid.UUID, error) {
	ulid_, err := ulid.Parse(s)
	if err != nil {
		return uuid.UUID{}, err
	}
	return uuid.UUID(ulid_), nil
}

// Returns ULID encoded string in lowercase
func String(uuid_ uuid.UUID) string {
	return strings.ToLower(ulid.ULID(uuid_).String())
}

// Returns the time from a timestamped and typed UUID
func Time(uuid_ uuid.UUID) time.Time {
	return ulid.Time(ulid.ULID(uuid_).Time())
}

// Returns the typeId from a timestamped and typed UUID
func TypeId(uuid_ uuid.UUID) uint16 {
	bytes, _ := uuid_.MarshalBinary()
	return getTypeId(&bytes)
}

// TypeId (uint16) of ttuuid is set by using the
// middle bit in each of the 16 (sixteen) 5-bit sequences from
// byte 07 to byte 16 (80 bits) of the byte array from given uuid
var bitmasks = [16]uint8{32, 1, 8, 64, 2, 16, 128, 4, 32, 1, 8, 64, 2, 16, 128, 4}
var indexes = [16]uint8{6, 6, 7, 8, 8, 9, 10, 10, 11, 11, 12, 13, 13, 14, 15, 15}

func getTypeId(bytes *[]byte) uint16 {
	var t uint16
	for i := 0; i <= 15; i++ {
		t_bit := ((*bytes)[indexes[i]] & bitmasks[i]) > 0
		if t_bit {
			t += (32768 >> i)
		}
	}
	return t
}

func setTypeId(bytes *[]byte, typeId uint16) {
	for i := 0; i <= 15; i++ {
		t_bit := (typeId & (32768 >> i)) > 0
		if t_bit {
			(*bytes)[indexes[i]] |= bitmasks[i]
		} else {
			(*bytes)[indexes[i]] &= (255 - bitmasks[i])
		}
	}
}
