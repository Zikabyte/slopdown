package parser

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestFileExt(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"main.go", ".go"},
		{"/home/me/app/Main.GO", ".go"},
		{`C:\Users\someone\proj\lib\main.dart`, ".dart"},
		{"a/b.c/d", ""},
		{"archive.tar.gz", ".gz"},
		{".gitignore", ""},
		{"Makefile", ""},
		{"trailing.", ""},
		{"  spaced.py  ", ".py"},
		{"weird.this is not an extension", ""},
		{"", ""},
	}
	for _, tc := range tests {
		if got := fileExt(tc.in); got != tc.want {
			t.Errorf("fileExt(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func claudeToolLine(id, tool, input string) string {
	return `{"type":"assistant","sessionId":"s","timestamp":"2026-03-01T10:00:00Z","message":{"id":"` + id +
		`","model":"model-alpha","content":[{"type":"tool_use","id":"t","name":"` + tool + `","input":` + input + `}]}}` + "\n"
}

func TestClaudeEditExtensions(t *testing.T) {
	in := claudeToolLine("m1", "Edit", `{"file_path":"/work/secret-project/app.py","old_string":"a","new_string":"b"}`) +
		claudeToolLine("m1", "Write", `{"file_path":"C:\\work\\secret-project\\Main.DART","content":"top secret body"}`) +
		claudeToolLine("m1", "MultiEdit", `{"file_path":"x/y.tsx","edits":[]}`) +
		claudeToolLine("m1", "NotebookEdit", `{"notebook_path":"n.ipynb","new_source":"s"}`) +
		claudeToolLine("m1", "Read", `{"file_path":"ignored.go"}`) +
		claudeToolLine("m1", "Bash", `{"command":"cat notes.md"}`) +
		claudeToolLine("m1", "Edit", `{"file_path":"Makefile"}`)
	events, _ := parseString(t, in)

	if len(events) != 1 {
		t.Fatalf("events = %d, want 1 merged assistant message", len(events))
	}
	want := []string{".py", ".dart", ".tsx", ".ipynb"}
	if !reflect.DeepEqual(events[0].EditExts, want) {
		t.Errorf("EditExts = %v, want %v", events[0].EditExts, want)
	}
	if events[0].Role != RoleAssistant {
		t.Errorf("role = %d, want assistant", events[0].Role)
	}
	// Privacy: nothing but the extensions may survive from the tool input.
	dump := fmt.Sprintf("%+v", events[0])
	for _, leak := range []string{"secret-project", "top secret body", "app.py", "notes.md"} {
		if strings.Contains(dump, leak) {
			t.Errorf("event leaks %q: %s", leak, dump)
		}
	}
}

func TestClaudeEditExtensionsSplitOverLines(t *testing.T) {
	// A message's tool calls arrive on later lines than its thinking block.
	in := `{"type":"assistant","message":{"id":"m1","model":"model-alpha","content":[{"type":"thinking","thinking":""}]}}` + "\n" +
		claudeToolLine("m1", "Edit", `{"file_path":"a.go"}`) +
		claudeToolLine("m1", "Edit", `{"file_path":"b.go"}`)
	events, _ := parseString(t, in)
	if len(events) != 1 || !reflect.DeepEqual(events[0].EditExts, []string{".go", ".go"}) {
		t.Fatalf("events = %+v, want one event with two .go edits", events)
	}
}

func codexToolLine(input string) string {
	// input is embedded as a JSON string, as in a real rollout.
	return `{"type":"response_item","timestamp":"2026-12-05T09:00:00Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"c","input":` +
		jsonString(input) + `}}` + "\n"
}

func jsonString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return `"` + r.Replace(s) + `"`
}

func TestCodexPatchExtensions(t *testing.T) {
	patch := "*** Begin Patch\n" +
		"*** Add File: /work/secret-project/new.py\n+print('x')\n" +
		"*** Update File: C:\\work\\secret-project\\App.JSX\n@@\n-a\n+b\n" +
		"*** Delete File: old.go\n" +
		"*** Update File: README\n" +
		"*** End Patch\n"
	events, _ := parseCodexString(t, codexToolLine(patch))

	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	e := events[0]
	if e.Role != RoleTool || !reflect.DeepEqual(e.EditExts, []string{".py", ".jsx"}) {
		t.Errorf("event = role %d exts %v, want RoleTool [.py .jsx] (Delete and extensionless skipped)", e.Role, e.EditExts)
	}
	dump := fmt.Sprintf("%+v", e)
	for _, leak := range []string{"secret-project", "print("} {
		if strings.Contains(dump, leak) {
			t.Errorf("event leaks %q: %s", leak, dump)
		}
	}
}

func TestCodexToolCallsWithoutPatchAreIgnored(t *testing.T) {
	for _, in := range []string{
		codexToolLine("ls -la"),
		codexToolLine("*** Delete File: gone.go\n"),
		`{"type":"response_item","payload":{"type":"custom_tool_call","name":"exec","input":{"not":"a string"}}}` + "\n",
		`{"type":"response_item","payload":{"type":"function_call","name":"wait","arguments":"{}"}}` + "\n",
	} {
		if events, _ := parseCodexString(t, in); len(events) != 0 {
			t.Errorf("%q: got %d events, want 0", in, len(events))
		}
	}
}
