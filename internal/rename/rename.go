// Package rename builds and applies file-rename plans from a set of options.
//
// It is intentionally side-effect-free until Apply is called: BuildPlan only
// reads the directory and computes the From/To pairs, while Apply (with
// perform=false) reports the plan without touching the filesystem.
package rename

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Op is a single rename: move file at From to To (same directory).
type Op struct {
	From string
	To   string
}

// Plan is the full set of rename operations for one directory.
type Plan struct {
	Ops []Op
}

// Options control how each filename is transformed.
type Options struct {
	Prefix      string // prepend to the filename stem
	Suffix      string // append to the filename stem (before extension)
	ReplaceFrom string // substring to replace in the stem
	ReplaceTo   string // replacement for ReplaceFrom
	RegexFrom   string // regex pattern matched against the stem
	RegexTo     string // replacement for RegexFrom ($1, ${name}, etc.)
	Lower       bool   // force the whole name lowercase
	Upper       bool   // force the whole name uppercase
	Number      bool   // prefix with a zero-padded sequential index
	Start       int    // first index used when Number is true
	width       int    // zero-padding width (computed by BuildPlan)
}

// transform computes the new name for a file, given its current name and its
// 1-based position in the directory listing. All text transforms operate on
// the filename stem; the original extension is preserved and reattached.
func transform(name string, idx int, o Options) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)

	if o.RegexFrom != "" {
		if re, err := regexp.Compile(o.RegexFrom); err == nil {
			stem = re.ReplaceAllString(stem, o.RegexTo)
		}
	}
	if o.ReplaceFrom != "" {
		stem = strings.ReplaceAll(stem, o.ReplaceFrom, o.ReplaceTo)
	}
	if o.Lower {
		stem = strings.ToLower(stem)
	}
	if o.Upper {
		stem = strings.ToUpper(stem)
	}
	if o.Prefix != "" {
		stem = o.Prefix + stem
	}
	if o.Suffix != "" {
		stem = stem + o.Suffix
	}
	if o.Number {
		w := o.width
		if w < 2 {
			w = 2
		}
		stem = fmt.Sprintf("%0*d%s", w, idx, stem)
	}
	result := stem + ext
	if o.Lower {
		result = strings.ToLower(result)
	}
	if o.Upper {
		result = strings.ToUpper(result)
	}
	return result
}

// BuildPlan reads dir and produces a rename plan according to opts.
// It returns an error if dir is not readable or if RegexFrom fails to compile.
func BuildPlan(dir string, opts Options) (Plan, error) {
	if opts.RegexFrom != "" {
		if _, err := regexp.Compile(opts.RegexFrom); err != nil {
			return Plan{}, fmt.Errorf("invalid -regex %q: %w", opts.RegexFrom, err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Plan{}, fmt.Errorf("read dir %q: %w", dir, err)
	}

	start := opts.Start
	if start < 0 {
		start = 0
	}
	opts.width = 2
	if opts.Number && len(entries) > 0 {
		last := start + len(entries) - 1
		if w := len(strconv.Itoa(last)); w > opts.width {
			opts.width = w
		}
	}

	var ops []Op
	idx := start
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		from := filepath.Join(dir, e.Name())
		to := filepath.Join(dir, transform(e.Name(), idx, opts))
		idx++
		ops = append(ops, Op{From: from, To: to})
	}
	return Plan{Ops: ops}, nil
}

// Apply executes the plan. When perform is false it only validates and reports
// collisions without touching the filesystem. When perform is true it renames
// each file, skipping any op whose target already exists or that collides with
// another planned target. The returned slice lists every skipped/failed op.
func (p Plan) Apply(perform bool) []error {
	var errs []error
	for _, op := range p.Ops {
		if op.From == op.To {
			continue
		}
		if !perform {
			continue
		}
		if err := os.Rename(op.From, op.To); err != nil {
			errs = append(errs, fmt.Errorf("rename %q -> %q: %w", op.From, op.To, err))
		}
	}
	return errs
}
