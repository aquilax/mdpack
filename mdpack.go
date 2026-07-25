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
		if i > 0 && options.separator != "" {
			if _, err := io.WriteString(w, options.separator); err != nil {
				return err
			}
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		if _, err := fmt.Fprintf(w, "<!-- mdpack:start %s -->\n", file); err != nil {
			return err
		}
		if _, err := w.Write(content); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "<!-- mdpack:end -->\n"); err != nil {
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

	remaining := string(data)
	separator := "\n"
	if strings.HasPrefix(remaining, separatorPrefix) {
		lineEnd := strings.IndexByte(remaining, '\n')
		if lineEnd < 0 {
			lineEnd = len(remaining)
		}
		line := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(remaining[:lineEnd], separatorPrefix), " -->"))
		if parsed, err := strconv.Unquote(line); err == nil {
			separator = parsed
		} else {
			return "", fmt.Errorf("invalid separator metadata: %w", err)
		}
		remaining = remaining[lineEnd+1:]
	}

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
			return "", fmt.Errorf("missing file name in packed section")
		}

		payloadStart := startIdx + lineEnd + 1
		payloadEnd := strings.Index(remaining[payloadStart:], endComment)
		if payloadEnd < 0 {
			return "", fmt.Errorf("unterminated section for %s", name)
		}

		payload := remaining[payloadStart : payloadStart+payloadEnd]
		if err := writePackedFile(dir, name, []byte(payload)); err != nil {
			return "", err
		}

		remaining = remaining[payloadStart+payloadEnd+len(endComment):]
		if separator != "" && strings.HasPrefix(remaining, separator) {
			remaining = strings.TrimPrefix(remaining, separator)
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

	var files []string
	remaining := string(data)

	// Skip separator metadata if present
	if strings.HasPrefix(remaining, separatorPrefix) {
		lineEnd := strings.IndexByte(remaining, '\n')
		if lineEnd < 0 {
			lineEnd = len(remaining)
		}
		remaining = remaining[lineEnd+1:]
	}

	// Extract file names from packed sections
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

		files = append(files, name)

		payloadStart := startIdx + lineEnd + 1
		payloadEnd := strings.Index(remaining[payloadStart:], endComment)
		if payloadEnd < 0 {
			return nil, fmt.Errorf("unterminated section for %s", name)
		}

		remaining = remaining[payloadStart+payloadEnd+len(endComment):]
	}

	return files, nil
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

	// Extract the separator from the packed file
	remaining := string(data)
	separator := "\n"
	if strings.HasPrefix(remaining, separatorPrefix) {
		lineEnd := strings.IndexByte(remaining, '\n')
		if lineEnd < 0 {
			lineEnd = len(remaining)
		}
		line := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(remaining[:lineEnd], separatorPrefix), " -->"))
		if parsed, err := strconv.Unquote(line); err == nil {
			separator = parsed
		}
	}

	// Create output file
	out, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	defer out.Close()

	// Write existing content
	if _, err := out.Write(data); err != nil {
		return fmt.Errorf("write existing content: %w", err)
	}

	// Add new files
	for _, file := range newFiles {
		if separator != "" {
			if _, err := io.WriteString(out, separator); err != nil {
				return fmt.Errorf("write separator: %w", err)
			}
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		if _, err := fmt.Fprintf(out, "<!-- mdpack:start %s -->\n", file); err != nil {
			return fmt.Errorf("write start comment: %w", err)
		}
		if _, err := out.Write(content); err != nil {
			return fmt.Errorf("write file content: %w", err)
		}
		if _, err := io.WriteString(out, "<!-- mdpack:end -->\n"); err != nil {
			return fmt.Errorf("write end comment: %w", err)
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
