package ttuuid

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The vectors are written by hand from the layout in the package comment, not
// computed with this package: in the 16 random characters, each type bit is
// the 4 (0b00100) bit of one character, most significant first. They pin the
// layout every stored ID depends on.
var vectors = []struct {
	id     string
	typeID uint16
}{
	{"00000000000000000000000000", 0},
	{"00000000004444444444444444", 0xFFFF},
	{"00000000004000000000000004", 0x8001},
	{"00000000004444440444404440", 65006}, // 0b1111110111101110
	{"01jeg8k3m04444440444404440", 65006},
	{"7zzzzzzzzzzzzzzzzzzzzzzzzz", 0xFFFF},
	{"7zzzzzzzzzvvvvvvvvvvvvvvvv", 0}, // v = 0b11011: every bit but the type bit
	{"7zzzzzzzzz0000000000000004", 1},
}

func TestTypeIdVectors(t *testing.T) {
	for _, v := range vectors {
		id, err := Parse(v.id)
		if err != nil {
			t.Fatalf("Parse(%q): %v", v.id, err)
		}
		if got := TypeId(id); got != v.typeID {
			t.Errorf("TypeId(%s) = %d, want %d", v.id, got, v.typeID)
		}
	}
}

func TestSetTypeIdVectors(t *testing.T) {
	for _, v := range vectors {
		id, _ := Parse(v.id)
		// Overwriting with the same type ID must leave the ID unchanged.
		bytes, _ := id.MarshalBinary()
		setTypeId(&bytes, v.typeID)
		if got := String(uuid.UUID(bytes)); got != v.id {
			t.Errorf("setTypeId(%s, %d) = %s", v.id, v.typeID, got)
		}
	}
	var zero [16]byte
	bytes := zero[:]
	setTypeId(&bytes, 65006)
	if got, want := String(uuid.UUID(bytes)), "00000000004444440444404440"; got != want {
		t.Errorf("setTypeId(zero, 65006) = %s, want %s", got, want)
	}
}

func TestMustNew(t *testing.T) {
	now := time.UnixMilli(1_765_000_000_123)
	for _, typeID := range []uint16{0, 1, 0x8000, 65006, 0xFFFF} {
		id := MustNew(now, typeID)
		if got := TypeId(id); got != typeID {
			t.Errorf("TypeId(MustNew(_, %d)) = %d", typeID, got)
		}
		if got := Time(id); !got.Equal(now) {
			t.Errorf("Time(MustNew(%v, _)) = %v", now, got)
		}
		parsed, err := Parse(String(id))
		if err != nil || parsed != id {
			t.Errorf("Parse(String(%v)) = %v, %v", id, parsed, err)
		}
	}
}

// Run with -race: the entropy source is shared by every caller.
func TestMustNewConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				if TypeId(MustNew(time.Now(), 65006)) != 65006 {
					t.Error("type ID lost")
					return
				}
			}
		}()
	}
	wg.Wait()
}
