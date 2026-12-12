// Package discover finds the log files each agent leaves on disk.
// It only lists and stats files; it never opens or changes them.
package discover

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Agent names, shared with the parsers and the --agent flag.
const (
	Claude = "claude"
	Codex  = "codex"
)

// Agents lists every supported agent in display order.
var Agents = []string{Claude, Codex}

// File is one log file on disk.
type File struct {
	Agent      string
	Path       string
	Size       int64
	Compressed bool // zstd-compressed rollout (.jsonl.zst)
	Subagent   bool // Claude Code subagent transcript, not written by the user
}

// Source is the result of looking for one agent's logs.
type Source struct {
	Agent string
	Dirs  []string // folders that were looked in, in priority order
	Roots []string // the subset of Dirs that exists
	Found bool     // at least one of Dirs exists
	Files []File   // sorted by path
}

// Find looks for the logs of the given agents under home. Unknown agent
// names are ignored. Unreadable entries are skipped, so one locked file never
// hides the rest.
func Find(home string, agents ...string) []Source {
	var out []Source
	for _, agent := range agents {
		dirs := dirsFor(home, agent)
		if dirs == nil {
			continue
		}
		src := Source{Agent: agent, Dirs: dirs}
		for _, dir := range dirs {
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				continue
			}
			src.Found = true
			src.Roots = append(src.Roots, dir)
			src.Files = append(src.Files, walk(agent, dir)...)
		}
		sort.Slice(src.Files, func(i, j int) bool { return src.Files[i].Path < src.Files[j].Path })
		out = append(out, src)
	}
	return out
}

func dirsFor(home, agent string) []string {
	switch agent {
	case Claude:
		return []string{filepath.Join(home, ".claude", "projects")}
	case Codex:
		return []string{
			filepath.Join(home, ".codex", "sessions"),
			filepath.Join(home, ".codex", "archived_sessions"),
		}
	}
	return nil
}

func walk(agent, root string) []File {
	var files []File
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		name := strings.ToLower(d.Name())
		compressed := strings.HasSuffix(name, ".jsonl.zst")
		if !compressed && !strings.HasSuffix(name, ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		files = append(files, File{
			Agent:      agent,
			Path:       path,
			Size:       info.Size(),
			Compressed: compressed,
			Subagent:   agent == Claude && inSubagentDir(root, path),
		})
		return nil
	})
	return files
}

// inSubagentDir reports whether path sits below a "subagents" folder.
func inSubagentDir(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(rel)), "/") {
		if part == "subagents" {
			return true
		}
	}
	return false
}
