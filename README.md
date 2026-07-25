# mdpack

A Go library and command line tool for combining markdown files into a single stream with per-file section comments, and for unpacking those streams back into individual files.

## Library usage

### Functional API

```go
package main

import (
    "os"

    "github.com/aquilax/mdpack"
)

func main() {
    files := []string{"docs/intro.md", "docs/usage.md"}
    _ = mdpack.Pack(os.Stdout, files, mdpack.WithSeparator("\n---\n"))

    _ = mdpack.UnpackFile("packed.md", "out")
    
    // List files in a package
    listed, _ := mdpack.ListFilesFromFile("packed.md")
    
    // Add files to existing package
    _ = mdpack.AddToPackage("packed.md", []string{"docs/new.md"}, "updated.md")
}
```

### Writer/Reader API

```go
package main

import (
    "os"

    "github.com/aquilax/mdpack"
)

func main() {
    // Writing files incrementally
    out, _ := os.Create("output.md")
    defer out.Close()
    
    w := mdpack.NewWriter(out, "\n")
    
    f1, _ := w.Create("intro.md")
    f1.Write([]byte("# Introduction"))
    f1.Close()
    
    f2, _ := w.Create("usage.md")
    f2.Write([]byte("# Usage"))
    f2.Close()
    
    w.Close()
    
    // Reading files
    file, _ := os.Open("output.md")
    r, _ := mdpack.NewReader(file)
    
    for _, f := range r.File {
        println(f.Name)
        println(string(f.Content))
    }
}
```

## Command line usage

```bash
go install ./cmd/mdpack
```

### Pack (combine files)

```bash
mdpack docs/intro.md docs/usage.md
mdpack --separator '---\n' docs/intro.md docs/usage.md
mdpack --output combined.md docs/intro.md docs/usage.md
```

### Unpack (extract files)

```bash
mdpack --unpack --dir out packed.md
mdpack --unpack packed.md
```

### List files

```bash
mdpack --list packed.md
```

### Add files to package

```bash
mdpack --add packed.md new.md
mdpack --add --output updated.md packed.md new.md
```

## Output format

The output wraps each input file in a comment block such as:

```md
<!-- mdpack:separator "\n" -->
<!-- mdpack:start docs/intro.md -->
# Intro
<!-- mdpack:end -->

<!-- mdpack:start docs/usage.md -->
# Usage
<!-- mdpack:end -->
```
