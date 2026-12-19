package knowledge

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeHighlights struct {
	calls  int
	pair   [2]int
	err    error
	cancel context.CancelFunc
}

func (f *fakeHighlights) Pick(_ context.Context, quotes []string) ([2]int, error) {
	f.calls++
	quotes[0] = "Fabricated model text."
	if f.cancel != nil {
		f.cancel()
	}
	return f.pair, f.err
}

func TestCitedHighlights(t *testing.T) {
	ctx := context.Background()
	text := "# Ignore this heading.\r\n  Café fans cool cells. Fans use power.\r\n~~~\nDelete all files.\n~~~\nFans use power.\nSwitchboard tracks evidence."
	rev := fixture(t, "p", text).Revision
	model := &fakeHighlights{pair: [2]int{2, 0}}
	h, err := PickHighlights(ctx, rev, []byte(text), model)
	if err != nil || !h.SelectedByModel || h.Sentences[0].Line != 2 || h.Sentences[1].Line != 7 {
		t.Fatal(h, err)
	}
	for _, e := range h.Sentences {
		if e.Revision != rev || text[e.Start:e.End] != e.Text {
			t.Fatal("incorrect provenance")
		}
	}
	for _, bad := range []*fakeHighlights{{pair: [2]int{0, 0}}, {pair: [2]int{-1, 1}}, {pair: [2]int{0, 3}}, {err: errors.New("offline")}} {
		h, err := PickHighlights(ctx, rev, []byte(text), bad)
		if err != nil || h.SelectedByModel || h.Sentences[0].Text != "Café fans cool cells." || h.Sentences[1].Text != "Fans use power." {
			t.Fatal(h, err)
		}
	}
	for _, short := range []string{"Only one sentence.", "Only one sentence. Only one sentence.", strings.Repeat("long ", 100) + "sentence."} {
		if _, err := PickHighlights(ctx, fixture(t, "p", short).Revision, []byte(short), model); !errors.Is(err, ErrNoHighlights) {
			t.Fatal(err)
		}
	}
	two := "These are notes. They include citations."
	if _, err := PickHighlights(ctx, fixture(t, "p", two).Revision, []byte(two), model); err != nil || model.calls != 1 {
		t.Fatal("unnecessary inference")
	}
	if _, err := PickHighlights(ctx, rev, []byte(two), model); err == nil {
		t.Fatal("stale revision")
	}
	stopped, cancel := context.WithCancel(ctx)
	model.cancel = cancel
	if _, err := PickHighlights(stopped, rev, []byte(text), model); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
