package mdpack

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPack(t *testing.T) {
	var buf bytes.Buffer
	files := []string{"testdata/a.md", "testdata/b.md"}

	if err := Pack(&buf, files); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	got := buf.String()
	want := "<!-- mdpack:separator \"\\n\" -->\n<!-- mdpack:start testdata/a.md -->\n---\ntitle: Document A\nauthor: Example Author\ndate: 2026-07-25\n---\n\n# A\n<!-- mdpack:end -->\n\n<!-- mdpack:start testdata/b.md -->\n# B\n<!-- mdpack:end -->\n"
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
	want := "<!-- mdpack:separator \"---\\n\" -->\n<!-- mdpack:start testdata/a.md -->\n---\ntitle: Document A\nauthor: Example Author\ndate: 2026-07-25\n---\n\n# A\n<!-- mdpack:end -->\n---\n<!-- mdpack:start testdata/b.md -->\n# B\n<!-- mdpack:end -->\n"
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

func TestWriter(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf, "\n")

	// Create and write first file
	f1, err := w.Create("file1.md")
	if err != nil {
		t.Fatalf("Create file1 failed: %v", err)
	}
	if _, err := f1.Write([]byte("Content 1")); err != nil {
		t.Fatalf("Write file1 failed: %v", err)
	}
	if err := f1.Close(); err != nil {
		t.Fatalf("Close file1 failed: %v", err)
	}

	// Create and write second file
	f2, err := w.Create("file2.md")
	if err != nil {
		t.Fatalf("Create file2 failed: %v", err)
	}
	if _, err := f2.Write([]byte("Content 2")); err != nil {
		t.Fatalf("Write file2 failed: %v", err)
	}
	if err := f2.Close(); err != nil {
		t.Fatalf("Close file2 failed: %v", err)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Close writer failed: %v", err)
	}

	// Verify output contains both files
	output := buf.String()
	if !bytes.Contains(buf.Bytes(), []byte("file1.md")) {
		t.Fatal("Output doesn't contain file1")
	}
	if !bytes.Contains(buf.Bytes(), []byte("file2.md")) {
		t.Fatal("Output doesn't contain file2")
	}
	if !bytes.Contains(buf.Bytes(), []byte("Content 1")) {
		t.Fatal("Output doesn't contain content 1")
	}
	if !bytes.Contains(buf.Bytes(), []byte("Content 2")) {
		t.Fatal("Output doesn't contain content 2")
	}

	// Verify separator is present
	if !strings.Contains(output, "<!-- mdpack:separator") {
		t.Fatal("Output doesn't contain separator metadata")
	}
}

func TestReader(t *testing.T) {
	// Create a package using Writer
	var buf bytes.Buffer
	w := NewWriter(&buf, "\n")

	f1, _ := w.Create("file1.md")
	f1.Write([]byte("Content 1"))
	f1.Close()

	f2, _ := w.Create("file2.md")
	f2.Write([]byte("Content 2"))
	f2.Close()

	w.Close()

	// Read it back using Reader
	r, err := NewReader(&buf)
	if err != nil {
		t.Fatalf("NewReader failed: %v", err)
	}

	if len(r.File) != 2 {
		t.Fatalf("expected 2 files, got %d", len(r.File))
	}

	if r.File[0].Name != "file1.md" {
		t.Fatalf("expected file1.md, got %s", r.File[0].Name)
	}
	if string(r.File[0].Content) != "Content 1" {
		t.Fatalf("expected 'Content 1', got %q", r.File[0].Content)
	}

	if r.File[1].Name != "file2.md" {
		t.Fatalf("expected file2.md, got %s", r.File[1].Name)
	}
	if string(r.File[1].Content) != "Content 2" {
		t.Fatalf("expected 'Content 2', got %q", r.File[1].Content)
	}
}

