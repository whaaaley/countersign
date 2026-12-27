package files

import "testing"

func patternsOf(b testing.TB, sources ...string) []Pattern {
	var out []Pattern
	for _, s := range sources {
		p, err := compile(s)
		if err != nil {
			b.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func TestAPatternMatchesNoNeighbourOfItsFolder(t *testing.T) {
	for _, c := range []struct {
		pattern, path  string
		matches, below bool
	}{
		{"scripts/check", "scripts/check", true, true},
		{"scripts/check", "scripts/checker", false, false},
		{"scripts/check", "scripts", false, true},
		{"scripts/check", "script", false, false},
		{"scripts/*", "scripts/check", true, true},
		{"scripts/*", "scripts2/check", false, false},
		{"scripts/**", "scripts/ci/check", true, true},
		{"**/check", "check", true, true},
		{"**/check", "scripts/ci/check", true, true},
	} {
		patterns := patternsOf(t, c.pattern)
		if got := Matched(c.path, patterns); got != c.matches {
			t.Errorf("%s matches %s: %v", c.pattern, c.path, got)
		}
		if got := reaches(c.path, false, patterns); got != c.below {
			t.Errorf("%s reaches below %s: %v", c.pattern, c.path, got)
		}
	}
}

func TestAPatternWithTheReplacementCharacterMatchesAByteThatIsNotUTF8(t *testing.T) {
	for path, want := range map[string]bool{"a\xff": true, "a\uFFFD": true, "ab": false, "b\xff": false} {
		if got := patternsOf(t, "a\uFFFD")[0].Matches(path); got != want {
			t.Errorf("a\uFFFD matches %q: %v", path, got)
		}
	}
}

func TestMatchingAsksForNoMemory(t *testing.T) {
	patterns := patternsOf(t, "scripts/check", ".github/workflows/**", "**/lint.*.ts")
	if n := testing.AllocsPerRun(100, func() {
		Matched("services/api/src/notes.operations.ts", patterns)
		reaches("services/api/src", false, patterns)
	}); n != 0 {
		t.Errorf("one file asks for memory %v times", n)
	}
}

func BenchmarkMatched(b *testing.B) {
	patterns := patternsOf(b, "scripts/check", ".github/workflows/**", ".hooks/*", "**/lint.*.ts")
	b.ReportAllocs()
	for b.Loop() {
		Matched("services/api/src/domains/notes/notes.operations.ts", patterns)
	}
}

func BenchmarkReaches(b *testing.B) {
	patterns := patternsOf(b, "scripts/check", ".github/workflows/**", ".hooks/*")
	b.ReportAllocs()
	for b.Loop() {
		reaches("services/api/src", false, patterns)
	}
}
