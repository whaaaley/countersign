// Command bench times countersign against git diff and sha256sum on 1,000 unchanged files, and writes results.json, results-time.svg and results-memory.svg.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

type spread struct {
	Min    float64 `json:"min"`
	Median float64 `json:"median"`
	Max    float64 `json:"max"`
}

type row struct {
	Tool    string `json:"tool"`
	Version string `json:"version"`
	Time    spread `json:"time"`
	Memory  spread `json:"memory"`
	times   []float64
	peaks   []float64
	command []string
}

func main() {
	if len(os.Args) != 8 {
		fail("usage: bench <runs> <load> <GNU time> <folder> <countersign version> <git version> <sha256sum version>")
	}
	runs, err := strconv.Atoi(os.Args[1])
	if err != nil || runs < 1 {
		fail("bench: the runs must be a positive number")
	}
	gnuTime, work := os.Args[3], os.Args[4]
	folder, peak := filepath.Join(work, "project"), filepath.Join(work, "peak")
	rows := []*row{
		{Tool: "countersign", Version: os.Args[5], command: []string{filepath.Join(work, "countersign"), "check"}},
		{Tool: "git", Version: os.Args[6], command: []string{"git", "diff", "--exit-code"}},
		{Tool: "sha256sum", Version: os.Args[7], command: []string{"sha256sum", "--check", "--quiet", filepath.Join(work, "sums")}},
	}
	// The tools take turns, so a busy moment slows them all, and the first three rounds only warm the caches.
	for i := range runs + 3 {
		for _, r := range rows {
			took := run(folder, r.command)
			// A process started from here counts this program's own memory in its peak on Linux, so the much smaller GNU time starts the one measured.
			run(folder, append([]string{gnuTime, "-f", "%M", "-o", peak}, r.command...))
			text, err := os.ReadFile(peak)
			kib, bad := strconv.ParseFloat(strings.TrimSpace(string(text)), 64)
			if err := cmp.Or(err, bad); err != nil {
				fail("bench: " + err.Error())
			}
			if i >= 3 {
				r.times, r.peaks = append(r.times, took), append(r.peaks, kib/1024)
			}
		}
	}
	for _, r := range rows {
		r.Time, r.Memory = summary(r.times), summary(r.peaks)
	}
	text, err := json.MarshalIndent(map[string]any{"go": runtime.Version(), "platform": runtime.GOOS, "arch": runtime.GOARCH, "load": os.Args[2], "runs": runs, "rows": rows}, "", "  ")
	if err != nil {
		fail("bench: " + err.Error())
	}
	write("results.json", string(text)+"\n")
	write("results-time.svg", chart("Time to check 1,000 unchanged files, median", "ms", rows, func(r *row) spread { return r.Time }))
	write("results-memory.svg", chart("Peak memory checking 1,000 unchanged files, median", "MiB", rows, func(r *row) spread { return r.Memory }))
}

// run gives the milliseconds the command took, and stops the benchmark unless it found every file unchanged.
func run(folder string, argv []string) float64 {
	command := exec.Command(argv[0], argv[1:]...)
	command.Dir = folder
	start := time.Now()
	out, err := command.CombinedOutput()
	took := time.Since(start)
	if err != nil {
		fail(fmt.Sprintf("bench: %s: %v: %s", argv, err, out))
	}
	return float64(took.Microseconds()) / 1000
}

func summary(values []float64) spread {
	slices.Sort(values)
	n := len(values)
	return spread{values[0], (values[(n-1)/2] + values[n/2]) / 2, values[n-1]}
}

func chart(title, unit string, rows []*row, pick func(*row) spread) string {
	var out strings.Builder
	most := 0.0
	for _, r := range rows {
		most = max(most, pick(r).Median)
	}
	for i, r := range rows {
		value, y, class := pick(r).Median, 44+22*i, "theirs"
		if i == 0 {
			class = "ours"
		}
		fmt.Fprintf(&out, `<text x="0" y="%d" class="label">%s %s</text>
<rect x="130" y="%d" width="%.1f" height="14" rx="3" class="%s"/>
<text x="720" y="%d" text-anchor="end" class="value">%.1f %s</text>
`, y, r.Tool, r.Version, y-11, value/most*480, class, y, value, unit)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 720 %d" role="img" aria-label="%s, of countersign, git and sha256sum">
<style>.label, .value, .title { font: 13px ui-sans-serif, system-ui, sans-serif; fill: #6e7781 } .title { font-size: 14px; font-weight: 600 } .value { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px } .theirs { fill: #8c959f; fill-opacity: 0.6 } .ours { fill: #2f81f7 }</style>
<text x="0" y="16" class="title">%s</text>
%s</svg>
`, 28+22*len(rows), title, title, out.String())
}

func write(name, text string) {
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		fail("bench: " + err.Error())
	}
}

func fail(reason string) {
	fmt.Fprintln(os.Stderr, reason)
	os.Exit(2)
}
