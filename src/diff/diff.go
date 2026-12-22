// Package diff shows how one text became another, line by line.
package diff

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// Unchanged lines shown on each side of a change.
	around = 3
	// Past this many changed lines the shortest diff costs more than it tells, so the rest shows as replaced.
	furthest = 1000
)

type edit struct {
	mark byte
	text string
}

type Diff struct {
	edits        []edit
	Gained, Lost int
}

func Of(old, new string) Diff {
	a, b := slices.Collect(strings.Lines(old)), slices.Collect(strings.Lines(new))
	head := 0
	for head < min(len(a), len(b)) && a[head] == b[head] {
		head++
	}
	tail := 0
	for tail < min(len(a), len(b))-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	edits := marked(' ', a[:head])
	edits = append(edits, shortest(a[head:len(a)-tail], b[head:len(b)-tail])...)
	d := Diff{edits: append(edits, marked(' ', a[len(a)-tail:])...)}
	for _, e := range d.edits {
		switch e.mark {
		case '+':
			d.Gained++
		case '-':
			d.Lost++
		}
	}
	return d
}

func marked(mark byte, texts []string) []edit {
	edits := make([]edit, len(texts))
	for i, text := range texts {
		edits[i] = edit{mark, text}
	}
	return edits
}

// shortest is the greedy algorithm of Myers, "An O(ND) Difference Algorithm and Its Variations", 1986.
func shortest(a, b []string) []edit {
	limit := min(len(a)+len(b), furthest)
	zero := limit + 1
	reach := make([]int, 2*zero+1)
	var trail [][]int
	for d := 0; d <= limit; d++ {
		trail = append(trail, slices.Clone(reach))
		for k := -d; k <= d; k += 2 {
			x, _ := enter(reach, zero, d, k)
			for x < len(a) && x-k < len(b) && a[x] == b[x-k] {
				x++
			}
			reach[zero+k] = x
			if x >= len(a) && x-k >= len(b) {
				return retrace(a, b, trail, zero)
			}
		}
	}
	return append(marked('-', a), marked('+', b)...)
}

// enter is how far into a the path of d changes is when it enters diagonal k, and whether its last change added a line of b.
func enter(reach []int, zero, d, k int) (x int, added bool) {
	switch {
	case d == 0:
		return 0, false
	case k == -d || k != d && reach[zero+k-1] < reach[zero+k+1]:
		return reach[zero+k+1], true
	}
	return reach[zero+k-1] + 1, false
}

func retrace(a, b []string, trail [][]int, zero int) []edit {
	var edits []edit
	x, y := len(a), len(b)
	for d := len(trail) - 1; d >= 0; d-- {
		start, added := enter(trail[d], zero, d, x-y)
		for x > start {
			x, y = x-1, y-1
			edits = append(edits, edit{' ', a[x]})
		}
		switch {
		case d == 0:
		case added:
			y--
			edits = append(edits, edit{'+', b[y]})
		default:
			x--
			edits = append(edits, edit{'-', a[x]})
		}
	}
	slices.Reverse(edits)
	return edits
}

// String shows each change with the lines around it, under a header that says where it starts in each text.
func (d Diff) String() string {
	var out strings.Builder
	near := make([]bool, len(d.edits))
	for i, e := range d.edits {
		if e.mark != ' ' {
			for j := max(0, i-around); j < min(len(near), i+around+1); j++ {
				near[j] = true
			}
		}
	}
	before, after := 1, 1
	for i, e := range d.edits {
		if near[i] {
			if i == 0 || !near[i-1] {
				fmt.Fprintf(&out, "@@ -%d +%d @@\n", before, after)
			}
			text, ended := strings.CutSuffix(e.text, "\n")
			fmt.Fprintf(&out, "%c%s\n", e.mark, Plain(text))
			if !ended {
				out.WriteString("\\ no line break at the end\n")
			}
		}
		if e.mark != '+' {
			before++
		}
		if e.mark != '-' {
			after++
		}
	}
	return out.String()
}

// Plain writes every character that does not print, a tab aside, as a Go escape, so no text can move the cursor or reorder what the user reads.
func Plain(text string) string {
	var out strings.Builder
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		if r == '\t' || r != unicode.ReplacementChar && unicode.IsPrint(r) {
			out.WriteString(text[:size])
		} else {
			out.WriteString(strings.Trim(strconv.QuoteToASCII(text[:size]), `"`))
		}
		text = text[size:]
	}
	return out.String()
}
