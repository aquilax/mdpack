package mdpack

import (
	"bytes"
	"os"
	"path/filepath"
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

func TestListFiles(t *testing.T) {
	var buf bytes.Buffer
	files := []string{"testdata/a.md", "testdata/b.md"}

	if err := Pack(&buf, files); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	listed, err := ListFiles(&buf)
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}

	if len(listed) != len(files) {
		t.Fatalf("expected %d files, got %d", len(files), len(listed))
	}

	for i, file := range files {
		if listed[i] != file {
			t.Fatalf("expected file %q at index %d, got %q", file, i, listed[i])
		}
	}
}

func TestAddToPackage(t *testing.T) {
	// Create initial packed file
	var buf bytes.Buffer
	initialFiles := []string{"testdata/a.md"}
	if err := Pack(&buf, initialFiles); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	// Write initial packed file
	tmpDir := t.TempDir()
	packedFile := filepath.Join(tmpDir, "packed.md")
	if err := os.WriteFile(packedFile, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("Write packed file failed: %v", err)
	}

	// Add new files
	newFiles := []string{"testdata/b.md"}
	outputFile := filepath.Join(tmpDir, "output.md")
	if err := AddToPackage(packedFile, newFiles, outputFile); err != nil {
		t.Fatalf("AddToPackage failed: %v", err)
	}

	// Verify the output contains both files
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Read output file failed: %v", err)
	}

	if !bytes.Contains(output, []byte("testdata/a.md")) {
		t.Fatal("Output doesn't contain initial file")
	}
	if !bytes.Contains(output, []byte("testdata/b.md")) {
		t.Fatal("Output doesn't contain added file")
	}

	// List files from output
	listedFiles, err := ListFilesFromFile(outputFile)
	if err != nil {
		t.Fatalf("ListFilesFromFile failed: %v", err)
	}

	if len(listedFiles) != 2 {
		t.Fatalf("expected 2 files, got %d", len(listedFiles))
	}
	if listedFiles[0] != "testdata/a.md" || listedFiles[1] != "testdata/b.md" {
		t.Fatalf("unexpected files: %v", listedFiles)
	}
}
