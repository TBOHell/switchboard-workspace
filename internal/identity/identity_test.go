package identity

import (
	"bytes"
	"testing"
	"time"
)

func TestVersionAndVariant(t *testing.T) {
	id, err := generate(time.UnixMilli(0x0123456789ab), bytes.NewReader(bytes.Repeat([]byte{255}, 10)))
	if err != nil || !Valid(id) || Text(id) != "01234567-89ab-7fff-bfff-ffffffffffff" {
		t.Fatal(Text(id), err)
	}
	for _, ms := range []int64{-1, 1 << 48} {
		if _, err := generate(time.UnixMilli(ms), bytes.NewReader(make([]byte, 10))); err == nil {
			t.Fatal(ms)
		}
	}
	if id, err := generate(time.Now(), bytes.NewReader([]byte{1})); err == nil || id != ([16]byte{}) {
		t.Fatal("partial ID")
	}
	seen := map[[16]byte]bool{}
	for i := 0; i < 1000; i++ {
		id, err := New()
		if err != nil || !Valid(id) || seen[id] {
			t.Fatal(id, err)
		}
		seen[id] = true
	}
}
func TestRecorded(t *testing.T) {
	zone := time.FixedZone("test", -6*3600)
	for _, ns := range []int64{-1, 0, 1, 123456789} {
		at := time.Unix(0, ns).In(zone)
		got, err := Recorded(at)
		if err != nil || got != time.UnixMicro(at.UnixMicro()).UTC() {
			t.Fatal(got, err)
		}
	}
	for _, at := range []time.Time{{}, time.Date(400000, 1, 1, 0, 0, 0, 0, time.UTC)} {
		if _, err := Recorded(at); err == nil {
			t.Fatal(at)
		}
	}
}
