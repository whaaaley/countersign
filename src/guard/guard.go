// Package guard compares the guarded files with what the user approved.
package guard

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/countersign/src/diff"
	"github.com/whaaaley/countersign/src/files"
	"github.com/whaaaley/countersign/src/records"
)

// Project is the guarded files as they stand, read once, beside what the user decided.
type Project struct {
	Root     string // the project's folder, with every symlink resolved
	Patterns []files.Pattern
	guarded  []files.Pattern // those of the list and of the approved one
	current  map[string]files.File
	records  *records.Records
}

// Part is one file of a change. Old is nil for an added file, and New for a deleted one.
type Part struct {
	Path     string
	Old, New *files.File
}

// Change is what waits on one answer: one file, or the whole list of a project never approved.
type Change struct {
	Path         string
	ID           string
	First        bool // the project was never approved
	Parts        []Part
	Gained, Lost int
	Rejected     string // the reason, when the user rejected this very change
}

// Open reads the project in the current folder. Close lets the next command in.
func Open() (*Project, error) {
	root, err := currentFolder()
	if err != nil {
		return nil, err
	}
	// Read once before the records, so a folder that is no project gets none, and again once this process has its turn.
	if _, err := files.ReadList(root); err != nil {
		return nil, err
	}
	p := &Project{Root: root}
	if p.records, err = records.Open(root); err != nil {
		return nil, err
	}
	if err := p.read(); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

func (p *Project) read() error {
	list, err := files.ReadList(p.Root)
	if err != nil {
		return err
	}
	if p.Patterns, err = files.Parse(list); err != nil {
		return fmt.Errorf("%s: %w", files.List, err)
	}
	if p.guarded, err = p.guards(p.records); err != nil {
		return err
	}
	p.current, err = files.Read(p.Root, p.guarded)
	if err == nil {
		// The list compared is the one parsed above, even if it was written to since.
		p.current[files.List] = files.File{Data: list}
	}
	return err
}

// guards is what the records' approved list and the list as it stands name together.
// A file the approved list names is guarded until the user approves a list without it.
func (p *Project) guards(r *records.Records) ([]files.Pattern, error) {
	list, ok := r.Approved[files.List]
	if !ok {
		return p.Patterns, nil
	}
	approved, err := files.Parse(list.Data)
	if err != nil {
		return nil, fmt.Errorf("the approved %s: %w", files.List, err)
	}
	return append(approved, p.Patterns...), nil
}

func (p *Project) Close() { p.records.Close() }

// State is the folder that holds the project's records.
func (p *Project) State() string { return p.records.Folder }

// Waiting is every change the user has not approved, by path.
func (p *Project) Waiting() []Change {
	approved := p.records.Approved
	paths := maps.Clone(p.current)
	maps.Copy(paths, approved)
	var parts []Part
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		part := Part{Path: path}
		if file, ok := approved[path]; ok {
			part.Old = &file
		}
		if file, ok := p.current[path]; ok {
			part.New = &file
		}
		if (part.Old == nil || part.New == nil || !part.Old.Equal(*part.New)) && p.Guards(path) {
			parts = append(parts, part)
		}
	}
	if approved == nil {
		return []Change{p.change(files.List, parts)}
	}
	var waiting []Change
	for _, part := range parts {
		waiting = append(waiting, p.change(part.Path, []Part{part}))
	}
	return waiting
}

func (p *Project) change(path string, parts []Part) Change {
	content, _ := json.Marshal(parts) // plain strings and bytes always become JSON
	c := Change{Path: path, ID: fmt.Sprintf("%x", sha256.Sum256(content))[:16], First: p.records.Approved == nil, Parts: parts}
	c.Rejected = p.records.Rejected[c.ID]
	for _, part := range parts {
		d := part.diff()
		c.Gained += d.Gained
		c.Lost += d.Lost
	}
	return c
}

func (p Part) diff() diff.Diff {
	var old, new string
	if p.Old != nil {
		old = string(p.Old.Data)
	}
	if p.New != nil {
		new = string(p.New.Data)
	}
	return diff.Of(old, new)
}

// String shows the whole change of one file, its lines and what they alone would not tell.
func (p Part) String() string {
	state := "changed"
	switch {
	case p.Old == nil && p.New.Link:
		state = "added, a symlink to the path below, which is not followed"
	case p.Old == nil:
		state = "added"
	case p.New == nil:
		state = "deleted"
	case p.New.Link && !p.Old.Link:
		state = "now a symlink to the path below, which is not followed"
	case p.New.Link:
		state = "a symlink that leads elsewhere, which is not followed"
	case p.Old.Link:
		state = "a file now, no longer a symlink"
	}
	was, is := p.Old != nil && p.Old.Exec, p.New != nil && p.New.Exec
	switch {
	case is && !was:
		state += ", now executable"
	case was && !is && p.New != nil:
		state += ", no longer executable"
	}
	return fmt.Sprintf("%s: %s\n%s", Name(p.Path), state, p.diff())
}

// Name is a path as the user should see it, quoted when a space or a character that does not print could mislead.
func Name(path string) string {
	if plain := diff.Plain(path); plain != path || strings.ContainsAny(path, " \t") {
		return `"` + plain + `"`
	}
	return path
}

// find gives the waiting change of each id, or an error when any names none, as when its file changed again.
func (p *Project) find(ids []string) ([]Change, error) {
	waiting := p.Waiting()
	var found []Change
	for _, id := range ids {
		i := slices.IndexFunc(waiting, func(c Change) bool { return c.ID == id })
		if i < 0 {
			return nil, fmt.Errorf("no change waits under id %s: it was answered, or the file changed since", diff.Plain(id))
		}
		found = append(found, waiting[i])
	}
	return found, nil
}

// Accept approves the content each id names, all of them or none.
func (p *Project) Accept(ids []string) ([]Change, error) {
	accepted, err := p.find(ids)
	if err != nil {
		return nil, err
	}
	next := *p.records
	next.Approved, next.Rejected = maps.Clone(next.Approved), maps.Clone(next.Rejected)
	if next.Approved == nil {
		next.Approved = map[string]files.File{}
	}
	var log []string
	for _, c := range accepted {
		for _, part := range c.Parts {
			if part.New == nil {
				delete(next.Approved, part.Path)
			} else {
				next.Approved[part.Path] = *part.New
			}
			log = append(log, fmt.Sprintf("accepted %s %s", Name(part.Path), c.ID))
		}
		delete(next.Rejected, c.ID)
	}
	// A file off the approved list and the one that waits is guarded no more.
	patterns, err := p.guards(&next)
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(next.Approved, func(path string, _ files.File) bool { return !files.Matched(path, patterns) })
	return accepted, p.save(next, log)
}

// save keeps the records as they were unless the new ones are safely written.
func (p *Project) save(next records.Records, log []string) error {
	guarded, err := p.guards(&next)
	if err != nil {
		return err
	}
	if err := next.Save(now(), log); err != nil {
		return err
	}
	p.records, p.guarded = &next, guarded
	return nil
}

// Reject keeps the change waiting and holds the reason beside it.
func (p *Project) Reject(id, reason string) (Change, error) {
	rejected, err := p.find([]string{id})
	if err != nil {
		return Change{}, err
	}
	reason = diff.Plain(reason)
	next := *p.records
	next.Rejected = maps.Clone(next.Rejected)
	next.Rejected[id] = reason
	return rejected[0], p.save(next, []string{fmt.Sprintf("rejected %s %s %s", Name(rejected[0].Path), id, reason)})
}

// Guards reports whether the path is a file the project guards.
func (p *Project) Guards(path string) bool {
	return files.Matched(path, p.guarded)
}

// Unused is every pattern of the list that matches no file, and so guards nothing yet.
func (p *Project) Unused() []string {
	var unused []string
	for _, pattern := range p.Patterns {
		if !slices.ContainsFunc(slices.Collect(maps.Keys(p.current)), pattern.Matches) {
			unused = append(unused, pattern.Source)
		}
	}
	return unused
}
