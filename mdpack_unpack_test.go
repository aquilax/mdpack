package mdpack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnpack(t *testing.T) {
	input := strings.NewReader("<!-- mdpack:separator \"\\n\" -->\n<!-- mdpack:start testdata/a.md -->\n# A\n<!-- mdpack:end -->\n\n<!-- mdpack:start testdata/b.md -->\n# B\n<!-- mdpack:end -->\n")
	dir := t.TempDir()

	if err := Unpack(input, dir); err != nil {
		t.Fatalf("Unpack failed: %v", err)
	}

	gotA, err := os.ReadFile(filepath.Join(dir, "testdata", "a.md"))
	if err != nil {
		t.Fatalf("read a.md: %v", err)
	}
	if string(gotA) != "# A\n" {
		t.Fatalf("unexpected a.md contents: %q", string(gotA))
	}

	gotB, err := os.ReadFile(filepath.Join(dir, "testdata", "b.md"))
	if err != nil {
		t.Fatalf("read b.md: %v", err)
	}
	if string(gotB) != "# B\n" {
		t.Fatalf("unexpected b.md contents: %q", string(gotB))
	}
}

func TestUnpackWithSeparator(t *testing.T) {
	input := strings.NewReader("<!-- mdpack:separator \"---\\n\" -->\n<!-- mdpack:start testdata/a.md -->\n# A\n<!-- mdpack:end -->\n")
	dir := t.TempDir()

	separator, err := UnpackWithSeparator(input, dir)
	if err != nil {
		t.Fatalf("UnpackWithSeparator failed: %v", err)
	}
	if separator != "---\n" {
		t.Fatalf("unexpected separator: %q", separator)
	}
}
