package compiler

import (
	"regexp"
	"strings"
	"testing"
)

func TestTypedIRRustCodeOnly(t *testing.T) {
	markers := "crate::example::.append_values("
	source := "pub fn f<'a>(x: &'a u8) {\n" +
		"let _ = b\"crate::example::.append_values(\";\n" +
		"let _ = \"escaped \\\" crate::example::.append_values(\";\n" +
		"let _ = r###\"crate::example::.append_values( \"# \"##\"###;\n" +
		"let _ = br#\"crate::example::.append_values(\"#;\n" +
		"let _ = cr\"crate::example::.append_values(\";\n" +
		"let _ = c\"crate::example::.append_values(\";\n" +
		"let _ = '\\" + "'" + "'; let _ = b'\\x41'; let _ = '\\u{1F600}'; let _ = '\u03b1';\n" +
		"let _ = '\"'; let _ = b'\\\\'; let _ = r#type;\n" +
		"// crate::example::.append_values(\r\n" +
		"// bare carriage return\rcrate::example::.append_values(\n" +
		"/* crate::example::.append_values( /* nested */ \" */\n" +
		"'outer: loop { break 'outer; }\n" +
		"crate::go_memory::qualified_heap_capacity(); x.append_values();\n" +
		"}\n"
	code, err := typedIRRustCodeOnly(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != len(source) {
		t.Fatalf("different lexical byte extent: %d != %d", len(code), len(source))
	}
	for i := range len(source) {
		if (source[i] == '\n' || source[i] == '\r') && source[i] != code[i] {
			t.Fatalf("changed line boundary at %d", i)
		}
	}
	for _, visible := range []string{"pub fn f<'a>(x: &'a u8)", "r#type", "'outer: loop { break 'outer; }",
		"crate::go_memory::qualified_heap_capacity()", "x.append_values()"} {
		if !strings.Contains(code, visible) {
			t.Fatalf("lost actual Rust code %q: %s", visible, code)
		}
	}
	if strings.Contains(code, markers) || strings.Contains(code, "nested") || strings.Count(code, ".append_values(") != 1 {
		t.Fatalf("literal/comment marker counted as code: %s", code)
	}
	modules := regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code, -1)
	if len(modules) != 1 || modules[0][1] != "go_memory" {
		t.Fatalf("counterfeit module reference survived: %v", modules)
	}

	// Counterfeit retains the raw text marker, but none of it is code.
	counterfeit := "/* crate::example:: */ b\".append_values(\" r#\"crate::go_memory::qualified_heap_capacity\"#"
	only, err := typedIRRustCodeOnly(counterfeit)
	if err != nil || strings.Contains(only, "crate::") || strings.Contains(only, ".append_values(") {
		t.Fatalf("comment/literal counterfeit survived: %q %v", only, err)
	}
	// A raw identifier is not a raw string; actual references remain.
	identifier := "crate::r#type::f();"
	only, err = typedIRRustCodeOnly(identifier)
	if err != nil || only != identifier {
		t.Fatalf("raw identifier changed: %q %v", only, err)
	}
}

func TestTypedIRRustCodeOnlyRefusesMalformedInput(t *testing.T) {
	for _, source := range []string{
		"/* unterminated", "/* nested /* */", "*/",
		"\"unterminated", "b\"escape\\", "r##\"wrong\"#",
		"br" + strings.Repeat("#", 256) + "\"\"",
		"'", "'ab'", "' ", "b'a", "'\\x0'", "'\\u{}'",
		string([]byte{0xff}), strings.Repeat(" ", 512<<10+1),
	} {
		if code, err := typedIRRustCodeOnly(source); err == nil || code != "" {
			t.Fatalf("accepted malformed lexical input: %q", source[:min(len(source), 64)])
		}
	}
}
