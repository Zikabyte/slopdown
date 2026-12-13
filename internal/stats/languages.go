package stats

import "sort"

// languageByExt maps a lowercase file extension to a programming language.
//
// Only programming languages are listed (web markup and styles count too).
// Documents and data such as .md, .txt, .json, .yml, .toml and .svg are left
// out on purpose, so "top programming language" is never Markdown. Related
// extensions share one name: JSX counts as JavaScript, TSX as TypeScript.
// Add a line here to teach slopdown a new language.
var languageByExt = map[string]string{
	".go": "Go",

	".py": "Python", ".pyi": "Python",
	".ipynb": "Jupyter Notebook",

	".js": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript", ".jsx": "JavaScript",
	".ts": "TypeScript", ".mts": "TypeScript", ".cts": "TypeScript", ".tsx": "TypeScript",
	".vue": "Vue", ".svelte": "Svelte",

	".html": "HTML", ".htm": "HTML",
	".css": "CSS", ".scss": "CSS", ".sass": "CSS", ".less": "CSS",

	".dart": "Dart",
	".rs":   "Rust",
	".java": "Java",
	".kt":   "Kotlin", ".kts": "Kotlin",
	".swift": "Swift",
	".c":     "C", ".h": "C",
	".cpp": "C++", ".cc": "C++", ".cxx": "C++", ".hpp": "C++", ".hh": "C++",
	".cs": "C#",
	".m":  "Objective-C", ".mm": "Objective-C",
	".rb":  "Ruby",
	".php": "PHP",
	".lua": "Lua",
	".pl":  "Perl",
	".r":   "R",
	".jl":  "Julia",
	".zig": "Zig",
	".nim": "Nim",
	".sol": "Solidity",

	".scala": "Scala",
	".ex":    "Elixir", ".exs": "Elixir",
	".erl": "Erlang",
	".hs":  "Haskell",
	".clj": "Clojure",

	".sh": "Shell", ".bash": "Shell", ".zsh": "Shell",
	".ps1": "PowerShell",
	".sql": "SQL",
}

// LanguageOf returns the programming language for a lowercase extension such
// as ".go", or "" when the extension is not a programming language.
func LanguageOf(ext string) string {
	return languageByExt[ext]
}

// LanguageCounts maps a language name to how many file edits it received.
type LanguageCounts map[string]int

// LanguageShare is one language and its share of all file edits (0 to 1).
type LanguageShare struct {
	Name  string
	Share float64
}

// TopLanguages returns up to n languages, most edited first, with their
// shares of all edits. Ties go to the alphabetically first name.
func TopLanguages(c LanguageCounts, n int) []LanguageShare {
	total := 0
	var out []LanguageShare
	for lang, edits := range c {
		if edits > 0 {
			total += edits
			out = append(out, LanguageShare{Name: lang})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := c[out[i].Name], c[out[j].Name]
		if a != b {
			return a > b
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > n {
		out = out[:n]
	}
	for i := range out {
		out[i].Share = float64(c[out[i].Name]) / float64(total)
	}
	return out
}

// TopLanguage returns the most-edited language and its share of all edits
// (0 to 1). Ties go to the alphabetically first name. An empty input returns
// "" and 0.
func TopLanguage(c LanguageCounts) (name string, share float64) {
	top := TopLanguages(c, 1)
	if len(top) == 0 {
		return "", 0
	}
	return top[0].Name, top[0].Share
}

// Languages lists every language slopdown knows, sorted by name. The debug
// logo view uses it to check that each language has a logo.
func Languages() []string {
	seen := map[string]bool{}
	var out []string
	for _, lang := range languageByExt {
		if !seen[lang] {
			seen[lang] = true
			out = append(out, lang)
		}
	}
	sort.Strings(out)
	return out
}
