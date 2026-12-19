package knowledge

import (
	"context"
	"strings"
	"testing"
)

func TestTopicLine(t *testing.T) {
	for _, c := range Concepts() {
		for _, s := range append(c.Aliases, c.Label) {
			if got := ResolveTopic(strings.ToUpper(s)); got != c.Label {
				t.Fatalf("%q resolved to %q", s, got)
			}
			n, err := TopicLine(context.Background(), "unrelated\r\n"+s, c.Label)
			if err != nil || n != 2 {
				t.Fatal(s, n, err)
			}
		}
	}
	for _, q := range []string{"What is PKE?", "M30", "", "PKE and Library", strings.Repeat(" ", 513) + "PKE"} {
		if ResolveTopic(q) != "" {
			t.Fatal("unexpected query expansion", q)
		}
	}
	if n, _ := TopicLine(context.Background(), "M30\n\nKnowledge Engine", "m3"); n != 3 {
		t.Fatal(n)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := TopicLine(ctx, "Recovery", "restore"); err != context.Canceled {
		t.Fatal(err)
	}
}
