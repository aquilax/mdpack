package mdpack

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	startCommentPrefix = "<!-- mdpack:start "
	endComment         = "<!-- mdpack:end -->"
	separatorPrefix    = "<!-- mdpack:separator "
)

// PackOption configures the packer.
type PackOption func(*packOptions)

type packOptions struct {
	separator string
}

// WithSeparator sets the separator inserted between packed documents.
func WithSeparator(separator string) PackOption {
	return func(o *packOptions) {
		o.separator = separator
	}
}

// Pack writes multiple markdown files into a single stream using section comments.
//
// The output format is similar to helm template and looks like:
// <!-- mdpack:start path/to/file.md -->
// <contents>
// <!-- mdpack:end -->
//
// A separator is inserted between files when provided.
func Pack(w io.Writer, files []string, opts ...PackOption) error {
	options := packOptions{separator: "\n"}
	for _, opt := range opts {
		opt(&options)
	}

	if _, err := fmt.Fprintf(w, "<!-- mdpack:separator %q -->\n", options.separator); err != nil {
		return err
	}

	for i, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		if err := writeFileSection(w, file, content, options.separator, i == 0); err != nil {
			return err
		}
	}

	return nil
}

// PackFiles is a convenience helper that packs files from disk into a writer.
func PackFiles(w io.Writer, files []string, opts ...PackOption) error {
	return Pack(w, files, opts...)
}

// PackPath packs all markdown files under a directory recursively.
func PackPath(w io.Writer, root string, opts ...PackOption) error {
	entries, err := filepath.Glob(filepath.Join(root, "*.md"))
	if err != nil {
		return err
	}
	return Pack(w, entries, opts...)
}

// Unpack reconstructs markdown files from a packed stream written by Pack.
func Unpack(r io.Reader, dir string) error {
	_, err := UnpackWithSeparator(r, dir)
	return err
}

// UnpackWithSeparator reconstructs markdown files from a packed stream written by Pack
// and returns the separator stored in the packed metadata.
func UnpackWithSeparator(r io.Reader, dir string) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	separator, remaining, err := parseSeparator(string(data))
	if err != nil {
		return "", err
	}

	files, err := parsePackedFiles(remaining)
	if err != nil {
		return "", err
	}

	for _, file := range files {
		if err := writePackedFile(dir, file.Name, file.Content); err != nil {
			return "", err
		}
	}

	return separator, nil
}

// UnpackFile reads a packed markdown file from disk and writes the unpacked files into dir.
func UnpackFile(path, dir string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return Unpack(f, dir)
}

// ListFiles extracts and returns the list of files contained in a packed markdown stream.
func ListFiles(r io.Reader) ([]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	_, remaining, err := parseSeparator(string(data))
	if err != nil {
		return nil, err
	}

	files, err := parsePackedFiles(remaining)
	if err != nil {
		return nil, err
	}

	var fileNames []string
	for _, file := range files {
		fileNames = append(fileNames, file.Name)
	}
	return fileNames, nil
}

// ListFilesFromFile reads a packed markdown file and returns the list of files it contains.
func ListFilesFromFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ListFiles(f)
}

// AddToPackage appends new files to an existing packed markdown file.
// The output is written to a new file or overwritten if the same path is provided.
func AddToPackage(packedFile string, newFiles []string, outputFile string) error {
	// Read existing packed file
	f, err := os.Open(packedFile)
	if err != nil {
		return fmt.Errorf("open packed file: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("read packed file: %w", err)
	}

	// Parse separator and files from existing package
	separator, remaining, err := parseSeparator(string(data))
	if err != nil {
		return fmt.Errorf("parse separator: %w", err)
	}

	files, err := parsePackedFiles(remaining)
	if err != nil {
		return fmt.Errorf("parse files: %w", err)
	}

	// Create output file
	out, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	defer out.Close()

	// Write separator metadata
	if _, err := fmt.Fprintf(out, "<!-- mdpack:separator %q -->\n", separator); err != nil {
		return fmt.Errorf("write separator metadata: %w", err)
	}

	// Write existing files
	for i, file := range files {
		if err := writeFileSection(out, file.Name, file.Content, separator, i == 0); err != nil {
			return err
		}
	}

	// Add new files
	for i, file := range newFiles {
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		isFirst := len(files) == 0 && i == 0
		if err := writeFileSection(out, file, content, separator, isFirst); err != nil {
			return err
		}
	}

	return nil
}

func writePackedFile(dir, name string, payload []byte) error {
	cleanName := filepath.Clean(name)
	if cleanName == "." || cleanName == ".." || strings.HasPrefix(cleanName, ".."+string(os.PathSeparator)) || filepath.IsAbs(cleanName) {
		return fmt.Errorf("invalid file name %q", name)
	}

	target := filepath.Join(dir, cleanName)
	rel, err := filepath.Rel(dir, target)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("invalid file name %q", name)
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, payload, 0o644)
}

// Writer provides an interface similar to zip.Writer for incrementally adding files to a package.
type Writer struct {
	w             io.Writer
	separator     string
	first         bool
	closed        bool
	headerWritten bool
}

// NewWriter creates a new Writer that writes to w.
// The separator is the text inserted between packed files (default is "\n").
func NewWriter(w io.Writer, separator string) *Writer {
	if separator == "" {
		separator = "\n"
	}
	return &Writer{
		w:         w,
		separator: separator,
		first:     true,
		closed:    false,
	}
}

// Create adds a new file to the package with the given name.
// It returns a WriteCloser that buffers the file content.
// The file is written to the package when the WriteCloser is closed.
func (w *Writer) Create(name string) (io.WriteCloser, error) {
	if w.closed {
		return nil, fmt.Errorf("writer already closed")
	}

	// Write separator metadata on first create
	if !w.headerWritten {
		if _, err := fmt.Fprintf(w.w, "<!-- mdpack:separator %q -->\n", w.separator); err != nil {
			return nil, fmt.Errorf("write separator metadata: %w", err)
		}
		w.headerWritten = true
	}

	return &fileWriter{
		parent: w,
		name:   name,
		buf:    &strings.Builder{},
	}, nil
}

// Close finalizes the package and writes any pending data.
func (w *Writer) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	return nil
}

// fileWriter buffers content for a single file in a package.
type fileWriter struct {
	parent *Writer
	name   string
	buf    *strings.Builder
}

// Write appends data to the file buffer.
func (fw *fileWriter) Write(p []byte) (int, error) {
	return fw.buf.Write(p)
}

// Close writes the file to the package.
func (fw *fileWriter) Close() error {
	content := []byte(fw.buf.String())
	if err := writeFileSection(fw.parent.w, fw.name, content, fw.parent.separator, fw.parent.first); err != nil {
		return err
	}
	fw.parent.first = false
	return nil
}

// File represents a single file within a package.
type File struct {
	Name    string
	Content []byte
}

// Reader provides an interface similar to zip.Reader for reading files from a package.
type Reader struct {
	File []*File
}

// NewReader creates a new Reader that reads from r.
// It parses the entire package stream and makes all files available.
func NewReader(r io.Reader) (*Reader, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read package: %w", err)
	}

	_, remaining, err := parseSeparator(string(data))
	if err != nil {
		return nil, err
	}

	files, err := parsePackedFiles(remaining)
	if err != nil {
		return nil, err
	}

	return &Reader{File: files}, nil
}

// Helper functions to reduce code duplication

// parseSeparator extracts and parses the separator metadata from packed data.
// Returns the separator string, remaining data, and any error.
func parseSeparator(data string) (string, string, error) {
	separator := "\n"
	remaining := data

	if strings.HasPrefix(remaining, separatorPrefix) {
		lineEnd := strings.IndexByte(remaining, '\n')
		if lineEnd < 0 {
			lineEnd = len(remaining)
		}
		line := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(remaining[:lineEnd], separatorPrefix), " -->"))
		if parsed, err := strconv.Unquote(line); err == nil {
			separator = parsed
		} else {
			return "", "", fmt.Errorf("invalid separator metadata: %w", err)
		}
		remaining = remaining[lineEnd+1:]
	}

	return separator, remaining, nil
}

// parsePackedFiles extracts all files from packed data.
// The input should be the remaining data after separator parsing.
func parsePackedFiles(remaining string) ([]*File, error) {
	var files []*File

	for len(remaining) > 0 {
		startIdx := strings.Index(remaining, startCommentPrefix)
		if startIdx < 0 {
			break
		}

		lineEnd := strings.IndexByte(remaining[startIdx:], '\n')
		if lineEnd < 0 {
			lineEnd = len(remaining[startIdx:])
		}

		line := remaining[startIdx : startIdx+lineEnd]
		name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, startCommentPrefix), " -->"))
		if name == "" {
			return nil, fmt.Errorf("missing file name in packed section")
		}

		payloadStart := startIdx + lineEnd + 1
		payloadEnd := strings.Index(remaining[payloadStart:], endComment)
		if payloadEnd < 0 {
			return nil, fmt.Errorf("unterminated section for %s", name)
		}

		content := remaining[payloadStart : payloadStart+payloadEnd]
		files = append(files, &File{
			Name:    name,
			Content: []byte(content),
		})

		remaining = remaining[payloadStart+payloadEnd+len(endComment):]
	}

	return files, nil
}

// writeFileSection writes a single file section to a writer with optional separator.
func writeFileSection(w io.Writer, name string, content []byte, separator string, isFirst bool) error {
	// Write separator if not first file
	if !isFirst && separator != "" {
		if _, err := io.WriteString(w, separator); err != nil {
			return fmt.Errorf("write separator: %w", err)
		}
	}

	// Write file header
	if _, err := fmt.Fprintf(w, "<!-- mdpack:start %s -->\n", name); err != nil {
		return fmt.Errorf("write start comment: %w", err)
	}

	// Write file content
	if _, err := w.Write(content); err != nil {
		return fmt.Errorf("write file content: %w", err)
	}

	// Write file footer
	if _, err := io.WriteString(w, "<!-- mdpack:end -->\n"); err != nil {
		return fmt.Errorf("write end comment: %w", err)
	}

	return nil
}
