package sqlsplit

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSplitString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "empty input",
			input:    "",
			expected: nil,
		},
		{
			name:     "whitespace only",
			input:    "   \n\t  ",
			expected: nil,
		},
		{
			name:     "single statement without semicolon",
			input:    "SELECT 1",
			expected: []string{"SELECT 1"},
		},
		{
			name:     "single statement with semicolon",
			input:    "SELECT 1;",
			expected: []string{"SELECT 1;"},
		},
		{
			name:     "multiple statements",
			input:    "SELECT 1; SELECT 2; SELECT 3;",
			expected: []string{"SELECT 1;", "SELECT 2;", "SELECT 3;"},
		},
		{
			name:     "statements with newlines",
			input:    "SELECT 1;\nSELECT 2;\nSELECT 3;",
			expected: []string{"SELECT 1;", "SELECT 2;", "SELECT 3;"},
		},
		{
			name:     "last statement without semicolon",
			input:    "SELECT 1; SELECT 2",
			expected: []string{"SELECT 1;", "SELECT 2"},
		},

		// String literals
		{
			name:     "single quoted string",
			input:    "SELECT 'hello; world';",
			expected: []string{"SELECT 'hello; world';"},
		},
		{
			name:     "double quoted string",
			input:    `SELECT "hello; world";`,
			expected: []string{`SELECT "hello; world";`},
		},
		{
			name:     "backtick identifier",
			input:    "SELECT `column;name`;",
			expected: []string{"SELECT `column;name`;"},
		},
		{
			name:     "escaped single quote in string",
			input:    `SELECT 'it''s working';`,
			expected: []string{`SELECT 'it''s working';`},
		},
		{
			name:     "escaped double quote in string",
			input:    `SELECT "hello ""world""";`,
			expected: []string{`SELECT "hello ""world""";`},
		},
		{
			name:     "backslash escaped quote",
			input:    `SELECT 'hello\'; world';`,
			expected: []string{`SELECT 'hello\'; world';`},
		},
		{
			name:     "escaped backtick via doubling",
			input:    "SELECT `col``name`;",
			expected: []string{"SELECT `col``name`;"},
		},
		{
			name:     "multiple strings",
			input:    `SELECT 'a', "b", 'c';`,
			expected: []string{`SELECT 'a', "b", 'c';`},
		},

		// Comments
		{
			name:     "line comment",
			input:    "SELECT 1; -- comment\nSELECT 2;",
			expected: []string{"SELECT 1;", "-- comment\nSELECT 2;"},
		},
		{
			name:     "line comment with semicolon",
			input:    "SELECT 1 -- comment; still comment\n;",
			expected: []string{"SELECT 1 -- comment; still comment\n;"},
		},
		{
			name:     "block comment",
			input:    "SELECT /* comment */ 1;",
			expected: []string{"SELECT /* comment */ 1;"},
		},
		{
			name:     "block comment with semicolon",
			input:    "SELECT /* ; */ 1;",
			expected: []string{"SELECT /* ; */ 1;"},
		},
		{
			name:     "multiline block comment",
			input:    "SELECT /* line1\nline2\n;line3 */ 1;",
			expected: []string{"SELECT /* line1\nline2\n;line3 */ 1;"},
		},
		{
			name:     "block comment with asterisks",
			input:    "SELECT /* ** */ 1;",
			expected: []string{"SELECT /* ** */ 1;"},
		},
		{
			name:     "block comment with slashes",
			input:    "SELECT /* // */ 1;",
			expected: []string{"SELECT /* // */ 1;"},
		},

		// Complex cases
		{
			name:     "mixed strings and comments",
			input:    "SELECT 'a' /* comment */ FROM t WHERE x = \"b\"; -- end",
			expected: []string{"SELECT 'a' /* comment */ FROM t WHERE x = \"b\";", "-- end"},
		},
		{
			name:     "semicolon in comment after string",
			input:    "SELECT 'test' -- ; comment\n;",
			expected: []string{"SELECT 'test' -- ; comment\n;"},
		},
		{
			name:     "create table statement",
			input:    "CREATE TABLE t (id INT, name VARCHAR(100)); INSERT INTO t VALUES (1, 'test');",
			expected: []string{"CREATE TABLE t (id INT, name VARCHAR(100));", "INSERT INTO t VALUES (1, 'test');"},
		},
		{
			name:     "procedure with multiple statements",
			input:    "CREATE PROCEDURE p() BEGIN SELECT 1; SELECT 2; END;",
			expected: []string{"CREATE PROCEDURE p() BEGIN SELECT 1;", "SELECT 2;", "END;"},
		},
		{
			name:     "semicolon only statement is yielded",
			input:    "SELECT 1;  ;SELECT 2;",
			expected: []string{"SELECT 1;", ";", "SELECT 2;"},
		},

		// Escaped backslash cases
		{
			name:     "escaped backslash before quote",
			input:    "SELECT 'hello\\\\'; SELECT 2;",
			expected: []string{"SELECT 'hello\\\\';", "SELECT 2;"},
		},
		{
			name:     "escaped backslash then concatenation",
			input:    "SELECT 'a\\\\'||'b';",
			expected: []string{"SELECT 'a\\\\'||'b';"},
		},
		{
			name:     "escaped backslash then escaped quote",
			input:    "SELECT 'a\\\\\\'b';",
			expected: []string{"SELECT 'a\\\\\\'b';"},
		},

		// Edge cases
		{
			name:     "sub",
			input:    `SELECT 1-/*a*/-2;SELECT 3/2*1*2/3;SELECT 3;`,
			expected: []string{"SELECT 1-/*a*/-2;", "SELECT 3/2*1*2/3;", "SELECT 3;"},
		},
		{
			name:     "dash not starting comment",
			input:    "SELECT 1-2;",
			expected: []string{"SELECT 1-2;"},
		},
		{
			name:     "slash not starting comment",
			input:    "SELECT 1/2;",
			expected: []string{"SELECT 1/2;"},
		},
		{
			name:     "asterisk not ending comment",
			input:    "SELECT 1*2;",
			expected: []string{"SELECT 1*2;"},
		},
		{
			name:     "unterminated string at EOF returns what was read",
			input:    "SELECT 'unterminated",
			expected: []string{"SELECT '"},
		},
		{
			name:     "unterminated comment at EOF",
			input:    "SELECT /* unterminated",
			expected: []string{"SELECT /* unterminated"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result []string
			for s, err := range SplitString(tt.input) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				result = append(result, s)
			}

			if !slices.Equal(result, tt.expected) {
				t.Errorf("mismatch\ninput:    %q\nexpected: %v\ngot:      %v", tt.input, tt.expected, result)
			}
		})
	}
}

func TestSplitBytes(t *testing.T) {
	input := []byte("SELECT 1; SELECT 2;")
	expected := []string{"SELECT 1;", "SELECT 2;"}

	var result []string
	for s, err := range SplitBytes(input) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		result = append(result, s)
	}

	if !slices.Equal(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestSplitFile(t *testing.T) {
	// Create temp file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.sql")
	content := "SELECT 1;\nSELECT 2;\nSELECT 3;"
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	iter, err := SplitFile(tmpFile)
	if err != nil {
		t.Fatalf("SplitFile failed: %v", err)
	}

	expected := []string{"SELECT 1;", "SELECT 2;", "SELECT 3;"}
	var result []string
	for s, err := range iter {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		result = append(result, s)
	}

	if !slices.Equal(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestSplitFileNotFound(t *testing.T) {
	_, err := SplitFile("/nonexistent/path/file.sql")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestSplitFileEarlyBreak(t *testing.T) {
	// Create temp file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.sql")
	content := "SELECT 1; SELECT 2; SELECT 3;"
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	iter, err := SplitFile(tmpFile)
	if err != nil {
		t.Fatalf("SplitFile failed: %v", err)
	}

	// Only read first statement, then break
	count := 0
	for s, err := range iter {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s == "SELECT 1;" {
			count++
		}
		break
	}

	if count != 1 {
		t.Errorf("expected to read 1 statement, got %d", count)
	}
}

func TestSplitReaderWithBufSize(t *testing.T) {
	input := "SELECT 1; SELECT 2;"
	expected := []string{"SELECT 1;", "SELECT 2;"}

	// Test with custom buffer size
	var result []string
	for s, err := range SplitReader(strings.NewReader(input), 1024) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		result = append(result, s)
	}

	if !slices.Equal(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}
