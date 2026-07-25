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
	list := flag.Bool("list", false, "list files in a packed markdown file")
	add := flag.Bool("add", false, "add files to an existing packed markdown file")
	dir := flag.String("dir", ".", "output directory for unpack mode")
	output := flag.String("output", "", "output file (pack mode) or output file for add mode (defaults to stdout or same as input)")
	flag.Parse()

	if *list {
		if len(flag.Args()) == 0 {
			fmt.Fprintln(os.Stderr, "mdpack: list requires a packed markdown file")
			os.Exit(2)
		}

		files, err := mdpack.ListFilesFromFile(flag.Arg(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
			os.Exit(1)
		}

		for _, file := range files {
			fmt.Println(file)
		}
		return
	}

	if *add {
		args := flag.Args()
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: mdpack --add [--output <file>] <packed-file> <file> [<file> ...]")
			os.Exit(2)
		}

		packedFile := args[0]
		newFiles := args[1:]
		outFile := *output
		if outFile == "" {
			outFile = packedFile
		}

		if err := mdpack.AddToPackage(packedFile, newFiles, outFile); err != nil {
			fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
			os.Exit(1)
		}
		return
	}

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
		fmt.Fprintln(os.Stderr, "usage: mdpack [--separator <text>] [--output <file>] <file> [<file> ...]")
		fmt.Fprintln(os.Stderr, "       mdpack --unpack [--dir <dir>] [<packed-file>]")
		fmt.Fprintln(os.Stderr, "       mdpack --list <packed-file>")
		fmt.Fprintln(os.Stderr, "       mdpack --add [--output <file>] <packed-file> <file> [<file> ...]")
		os.Exit(2)
	}

	// Determine output destination
	var out *os.File
	var err error
	if *output == "" {
		out = os.Stdout
	} else {
		out, err = os.Create(*output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
			os.Exit(1)
		}
		defer out.Close()
	}

	if err := mdpack.Pack(out, files, mdpack.WithSeparator(*separator)); err != nil {
		fmt.Fprintf(os.Stderr, "mdpack: %v\n", err)
		os.Exit(1)
	}
}
