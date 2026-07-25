# mdpack

A Go library and command line tool for combining markdown files into a single stream with per-file section comments, and for unpacking those streams back into individual files.

## Library usage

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
}
```

## Command line usage

```bash
go install ./cmd/mdpack
mdpack --separator '---\n' docs/intro.md docs/usage.md
mdpack --unpack --dir out packed.md
```

The output wraps each input file in a comment block such as:

```md
<!-- mdpack:start docs/intro.md -->
# Intro
<!-- mdpack:end -->
```
