package files

// Everything here runs for each file and folder of the project, once for each pattern.

func (p Pattern) Matches(path string) bool {
	return (p.loose || under(path, p.base)) && p.form.MatchString(path)
}

// Matched reports whether the path is the list itself or matches one of the patterns.
func Matched(path string, patterns []Pattern) bool {
	if path == List {
		return true
	}
	for i := range patterns {
		if patterns[i].Matches(path) {
			return true
		}
	}
	return false
}

// reaches reports whether a pattern can match below the folder. One named .git counts only when a pattern spells it out.
func reaches(path string, git bool, patterns []Pattern) bool {
	for i := range patterns {
		if base := patterns[i].base; under(base, path) || !git && under(path, base) {
			return true
		}
	}
	return false
}

// under reports whether the path is the folder or lies below it. Every path lies below the empty one, the project itself.
func under(path, folder string) bool {
	if folder == "" || path == folder {
		return true
	}
	return len(path) > len(folder) && path[len(folder)] == '/' && path[:len(folder)] == folder
}
