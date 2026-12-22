package diff

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// sides rebuilds both texts from the edits.
func sides(d Diff) (old, new string) {
	for _, e := range d.edits {
		if e.mark != '+' {
			old += e.text
		}
		if e.mark != '-' {
			new += e.text
		}
	}
	return old, new
}

// distance is the fewest lines added and removed, from the longest common subsequence.
func distance(a, b []string) int {
	row := make([]int, len(b)+1)
	for _, x := range a {
		corner := 0
		for j, y := range b {
			above := row[j+1]
			if x == y {
				row[j+1] = corner + 1
			} else {
				row[j+1] = max(above, row[j])
			}
			corner = above
		}
	}
	return len(a) + len(b) - 2*row[len(b)]
}

func TestOfIsShortestAndRebuildsBothTexts(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	text := func() string {
		var out strings.Builder
		for range random.IntN(12) {
			out.WriteString(string(rune('a'+random.IntN(4))) + "\n")
		}
		if random.IntN(3) == 0 {
			out.WriteString("a")
		}
		return out.String()
	}
	for range 20000 {
		a, b := text(), text()
		d := Of(a, b)
		if old, new := sides(d); old != a || new != b {
			t.Fatalf("Of(%q, %q) rebuilds %q and %q", a, b, old, new)
		}
		if want := distance(slices.Collect(strings.Lines(a)), slices.Collect(strings.Lines(b))); d.Gained+d.Lost != want {
			t.Fatalf("Of(%q, %q) changes %d lines, want %d", a, b, d.Gained+d.Lost, want)
		}
	}
}

func TestOfReplacesTextsTooFarApart(t *testing.T) {
	a, b := strings.Repeat("a\n", 2*furthest), strings.Repeat("b\n", 2*furthest)
	d := Of("same\n"+a, "same\n"+b)
	if old, new := sides(d); old != "same\n"+a || new != "same\n"+b || d.Gained != 2*furthest || d.Lost != 2*furthest {
		t.Fatalf("gained %d and lost %d", d.Gained, d.Lost)
	}
}

func TestString(t *testing.T) {
	for _, c := range []struct{ name, old, new, want string }{
		{"no change", "a\n", "a\n", ""},
		{"three lines around, two changes apart", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n10\n11\n12\n13\n",
			"@@ -2 +2 @@\n 2\n 3\n 4\n-5\n+five\n 6\n 7\n 8\n@@ -10 +10 @@\n 10\n 11\n 12\n+13\n"},
		{"a last line break gone", "a\n", "a", "@@ -1 +1 @@\n-a\n+a\n\\ no line break at the end\n"},
	} {
		if got := Of(c.old, c.new).String(); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPlainEscapesWhatDoesNotPrint(t *testing.T) {
	for text, want := range map[string]string{
		"a\tb é 世":        "a\tb é 世",
		"\x1b[2K\rok":     `\x1b[2K\rok`,
		"a\u202eb\u200bc": `a\u202eb\u200bc`,
		"\xff\ufffd":      `\xff\ufffd`,
		`"quoted" \ `:     `"quoted" \ `,
	} {
		if got := Plain(text); got != want {
			t.Errorf("Plain(%q) = %q, want %q", text, got, want)
		}
	}
}
