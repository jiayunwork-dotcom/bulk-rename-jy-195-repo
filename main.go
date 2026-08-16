// Command bulk-rename renames files in a directory according to a set of
// text transforms (prefix/suffix, case, substring or regex replacement, and
// sequential numbering). By default it runs in dry-run mode and only prints
// the planned renames; pass -apply to perform them.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"bulk-rename/internal/rename"
)

func main() {
	dir := flag.String("dir", "", "target directory containing files to rename (required)")
	prefix := flag.String("prefix", "", "prepend this string to each filename")
	suffix := flag.String("suffix", "", "append this string to each filename stem (before extension)")
	replaceFrom := flag.String("replace-from", "", "substring to replace in the filename stem")
	replaceTo := flag.String("replace-to", "", "replacement substring for -replace-from")
	regexFrom := flag.String("regex", "", "regex pattern to match in the filename stem")
	regexTo := flag.String("regex-to", "", "replacement for -regex (supports $1, ${name})")
	lower := flag.Bool("lower", false, "convert filenames to lowercase")
	upper := flag.Bool("upper", false, "convert filenames to uppercase")
	number := flag.Bool("number", false, "prefix each file with a zero-padded sequential index")
	start := flag.Int("start", 1, "starting index for -number")
	apply := flag.Bool("apply", false, "perform the renames (default: dry-run, print only)")
	flag.Parse()

	if *dir == "" {
		fatal("missing required -dir (the directory whose files to rename)")
	}
	info, err := os.Stat(*dir)
	if err != nil {
		fatal("cannot access -dir %q: %v", *dir, err)
	}
	if !info.IsDir() {
		fatal("-dir %q is not a directory", *dir)
	}

	plan, err := rename.BuildPlan(*dir, rename.Options{
		Prefix:      *prefix,
		Suffix:      *suffix,
		ReplaceFrom: *replaceFrom,
		ReplaceTo:   *replaceTo,
		RegexFrom:   *regexFrom,
		RegexTo:    *regexTo,
		Lower:       *lower,
		Upper:       *upper,
		Number:      *number,
		Start:       *start,
	})
	if err != nil {
		fatal("%v", err)
	}
	if len(plan.Ops) == 0 {
		fmt.Printf("no files to rename in %s\n", *dir)
		return
	}

	mode := "DRY-RUN"
	if *apply {
		mode = "APPLY"
	}
	fmt.Printf("[%s] %d planned rename(s) in %s\n", mode, len(plan.Ops), *dir)
	for _, op := range plan.Ops {
		fmt.Printf("  %s -> %s\n", filepath.Base(op.From), filepath.Base(op.To))
	}

	errs := plan.Apply(*apply)
	if len(errs) > 0 {
		fmt.Println("\nSkipped / failed:")
		for _, e := range errs {
			fmt.Printf("  ! %v\n", e)
		}
		if *apply {
			os.Exit(1)
		}
	}
	if !*apply {
		fmt.Println("\n(dry-run: no files were changed; add -apply to perform)")
	}
}

func fatal(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "bulk-rename: "+format+"\n", a...)
	os.Exit(1)
}
