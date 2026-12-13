package parser

import "strings"

// fileExt returns the lowercase extension of a file path, including the dot,
// or "" when there is none. It understands both / and \ separators because
// logs written on Windows keep their backslashes. A leading dot (".gitignore")
// is a name, not an extension.
func fileExt(path string) string {
	path = strings.TrimSpace(path)
	if i := strings.LastIndexAny(path, `/\`); i >= 0 {
		path = path[i+1:]
	}
	dot := strings.LastIndexByte(path, '.')
	if dot <= 0 || dot == len(path)-1 {
		return ""
	}
	ext := strings.ToLower(path[dot:])
	// Anything long or odd is not a real extension (a sentence, a hash).
	if len(ext) > 12 || strings.ContainsAny(ext, " \t\"'`") {
		return ""
	}
	return ext
}
