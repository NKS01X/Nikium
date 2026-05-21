package lsp

import (
	"Nikium/token"
	"strings"
	"testing"
)

func TestFormatNikium(t *testing.T) {
	input := `fn add(a, b) {
return a + b;
}
struct Point {
x: i64;
y: i64;
}`

	expectedSpaces := `fn add(a, b) {
    return a + b;
}
struct Point {
    x: i64;
    y: i64;
}`

	options := FormattingOptions{
		TabSize:      4,
		InsertSpaces: true,
	}

	formatted := FormatNikium(input, options)
	if formatted != expectedSpaces {
		t.Errorf("FormatNikium spaces failed.\nGot:\n%s\nExpected:\n%s", formatted, expectedSpaces)
	}

	optionsTabs := FormattingOptions{
		TabSize:      4,
		InsertSpaces: false,
	}
	expectedTabs := `fn add(a, b) {
\treturn a + b;
}
struct Point {
\tx: i64;
\ty: i64;
}`
	expectedTabs = strings.ReplaceAll(expectedTabs, "\\t", "\t")

	formattedTabs := FormatNikium(input, optionsTabs)
	if formattedTabs != expectedTabs {
		t.Errorf("FormatNikium tabs failed.\nGot:\n%s\nExpected:\n%s", formattedTabs, expectedTabs)
	}
}

func TestFindTokenAt(t *testing.T) {
	code := `let x = 10;
fn myFunc() {
    push(arr, 5);
}`

	tests := []struct {
		line       int
		char       int
		expected   string
		expectType token.TokenType
	}{
		{0, 4, "x", token.IDENT},
		{1, 3, "myFunc", token.IDENT},
		{2, 4, "push", token.IDENT},
	}

	for _, tt := range tests {
		tok, found := findTokenAt(code, tt.line, tt.char)
		if !found {
			t.Errorf("Token not found at line %d, char %d", tt.line, tt.char)
			continue
		}
		if tok.Literal != tt.expected {
			t.Errorf("At line %d, char %d: expected %s, got %s", tt.line, tt.char, tt.expected, tok.Literal)
		}
		if tok.Type != tt.expectType {
			t.Errorf("At line %d, char %d: expected type %s, got %s", tt.line, tt.char, tt.expectType, tok.Type)
		}
	}
}
