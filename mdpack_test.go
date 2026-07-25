package mdpack

import (
	"bytes"
	"testing"
)

func TestPack(t *testing.T) {
	var buf bytes.Buffer
	files := []string{"testdata/a.md", "testdata/b.md"}

	if err := Pack(&buf, files); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	got := buf.String()
	want := "<!-- mdpack:separator \"\\n\" -->\n<!-- mdpack:start testdata/a.md -->\n# A\n<!-- mdpack:end -->\n\n<!-- mdpack:start testdata/b.md -->\n# B\n<!-- mdpack:end -->\n"
	if got != want {
		t.Fatalf("unexpected output:\n got: %q\nwant: %q", got, want)
	}
}

func TestPackWithCustomSeparator(t *testing.T) {
	var buf bytes.Buffer
	files := []string{"testdata/a.md", "testdata/b.md"}

	if err := Pack(&buf, files, WithSeparator("---\n")); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	got := buf.String()
	want := "<!-- mdpack:separator \"---\\n\" -->\n<!-- mdpack:start testdata/a.md -->\n# A\n<!-- mdpack:end -->\n---\n<!-- mdpack:start testdata/b.md -->\n# B\n<!-- mdpack:end -->\n"
	if got != want {
		t.Fatalf("unexpected output:\n got: %q\nwant: %q", got, want)
	}
}
