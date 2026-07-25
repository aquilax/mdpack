package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aquilax/mdpack"
)

func main() {
	separator := flag.String("separator", "\n", "separator inserted between packed files")
	unpack := flag.Bool("unpack", false, "unpack a packed markdown stream into files")
	dir := flag.String("dir", ".", "output directory for unpack mode")
	flag.Parse()

	if *unpack {
		var input *os.File
		if len(flag.Args()) == 0 || flag.Arg(0) == "-" {
			input = os.Stdin
		} else {
			var err error
			input, err = os.Open(flag.Arg(0))
			if err != nil {
				fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
				os.Exit(1)
			}
			defer input.Close()
		}

		if err := mdpack.Unpack(input, *dir); err != nil {
			fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
			os.Exit(1)
		}
		return
	}

	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "usage: mdpack [--separator <text>] <file> [<file> ...]")
		fmt.Fprintln(os.Stderr, "       mdpack --unpack [--dir <dir>] [<packed-file>]")
		os.Exit(2)
	}

	if err := mdpack.Pack(os.Stdout, files, mdpack.WithSeparator(*separator)); err != nil {
		fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
		os.Exit(1)
	}
}
