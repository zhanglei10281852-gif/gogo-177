package draft

import (
	"strings"
	"testing"
)

// TestATreadleThatMovesEveryShaftIsRefused covers the one tie-up that looks like
// a tie-up and is not weaving. On a pick where every shaft moves together, the
// whole warp goes the same way at once: the weft crosses the entire width without
// a single end over it, so nothing is caught and nothing is woven on that pick. It
// is also the easiest tie-up to mistype, because a row of every shaft is what a
// blank row looks like when a column has slipped, and a draft carrying one has to
// be refused rather than faithfully turned into a drawdown, a lift plan and a
// yarn order for cloth that will fall apart.
func TestATreadleThatMovesEveryShaftIsRefused(t *testing.T) {
	const sound = "shafts 4\ntreadles 4\nthreading 1 2 3 4\n" +
		"tieup 1 1 2\ntieup 2 2 3\ntieup 3 3 4\ntieup 4 1 4\ntreadling 1 2 3 4\n"
	if _, err := ParseString("sound.wif", sound); err != nil {
		t.Fatalf("the sound draft was refused: %v", err)
	}

	// The same draft with treadle 3 written down with every shaft on it.
	broken := strings.Replace(sound, "tieup 3 3 4", "tieup 3 1 2 3 4", 1)
	_, err := ParseString("broken.wif", broken)
	if err == nil {
		t.Fatalf("a treadle moving all four shafts was accepted")
	}
	for _, want := range []string{"broken.wif", "line 6", "treadle 3", "all 4 shafts"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}

	// It is refused wherever it is and however many shafts the loom has, and on the
	// first treadle as readily as the last.
	cases := []struct {
		name string
		text string
	}{
		{
			"two shafts, first treadle",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1 2\ntieup 2 2\ntreadling 1 2\n",
		},
		{
			"two shafts, last treadle",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 1 2\ntreadling 1 2\n",
		},
		{
			"eight shafts, written out of order",
			"shafts 8\ntreadles 2\nthreading 1 2 3 4 5 6 7 8\n" +
				"tieup 1 8 6 4 2 7 5 3 1\ntieup 2 1 3 5 7\ntreadling 1 2\n",
		},
		{
			"a treadle that is never even used",
			"shafts 4\ntreadles 4\nthreading 1 2 3 4\n" +
				"tieup 1 1 2\ntieup 2 2 3\ntieup 3 3 4\ntieup 4 1 2 3 4\ntreadling 1 2 3\n",
		},
	}
	for _, c := range cases {
		if _, err := ParseString("case.wif", c.text); err == nil {
			t.Errorf("%s was accepted", c.name)
		} else if !strings.Contains(err.Error(), "shafts, so on that pick the whole warp goes the same way") {
			t.Errorf("%s gave %v", c.name, err)
		}
	}

	// A treadle moving all but one shaft is not the same thing at all: that is a
	// perfectly good satin, and it is accepted.
	satin := "shafts 5\ntreadles 5\nthreading 1 2 3 4 5\n" +
		"tieup 1 2 3 4 5\ntieup 2 1 3 4 5\ntieup 3 1 2 4 5\ntieup 4 1 2 3 5\ntieup 5 1 2 3 4\n" +
		"treadling 1 3 5 2 4\n"
	d, err := ParseString("satin.wif", satin)
	if err != nil {
		t.Fatalf("a satin was refused: %v", err)
	}
	if got := len(d.TieUp(1)); got != 4 {
		t.Fatalf("the satin treadle moves %d shafts, want 4 of 5", got)
	}
	// Nor is a treadle moving a single shaft, which is the other extreme and is
	// also weaving.
	single := "shafts 4\ntreadles 4\nthreading 1 2 3 4\n" +
		"tieup 1 1\ntieup 2 2\ntieup 3 3\ntieup 4 4\ntreadling 1 2 3 4\n"
	if _, err := ParseString("single.wif", single); err != nil {
		t.Fatalf("a 1/3 twill was refused: %v", err)
	}
	// A treadle with nothing on it is refused too, for the other half of the same
	// reason: pressing it would move nothing.
	empty := "shafts 4\ntreadles 4\nthreading 1 2 3 4\n" +
		"tieup 1 1 2\ntieup 2 2 3\ntieup 4 1 4\ntreadling 1 2 4\n"
	if _, err := ParseString("empty.wif", empty); err == nil ||
		!strings.Contains(err.Error(), "never tied up") {
		t.Fatalf("a treadle tied to nothing gave %v", err)
	}
}
