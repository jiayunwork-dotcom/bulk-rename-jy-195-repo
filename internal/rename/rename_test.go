package rename

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestTransform(t *testing.T) {
	cases := []struct {
		name string
		in   string
		opts Options
		want string
	}{
		{"prefix+suffix", "photo.jpg", Options{Prefix: "vac_", Suffix: "_2023"}, "vac_photo_2023.jpg"},
		{"lower", "My Photo.PNG", Options{Lower: true}, "my photo.png"},
		{"upper", "report.pdf", Options{Upper: true}, "REPORT.PDF"},
		{"replace", "img 001.raw", Options{ReplaceFrom: " ", ReplaceTo: "_"}, "img_001.raw"},
		{"regex", "file_v2.txt", Options{RegexFrom: `v(\d+)`, RegexTo: "ver$1"}, "file_ver2.txt"},
		{"number", "shot.jpg", Options{Number: true, Start: 1}, "01shot.jpg"},
		{"number+prefix", "shot.jpg", Options{Number: true, Start: 1, Prefix: "trip_"}, "01trip_shot.jpg"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := transform(c.in, 1, c.opts)
			if got != c.want {
				t.Fatalf("transform(%q)=%q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestBuildPlan(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := BuildPlan(dir, Options{Prefix: "x_"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Ops) != 3 {
		t.Fatalf("got %d ops, want 3", len(plan.Ops))
	}
	if got := filepath.Base(plan.Ops[0].To); got != "x_a.txt" {
		t.Fatalf("op0.To base = %q, want x_a.txt", got)
	}
}

func TestBuildPlanNumbering(t *testing.T) {
	dir := t.TempDir()
	const n = 12
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("f%02d.dat", i)
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := BuildPlan(dir, Options{Number: true, Start: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Ops) != n {
		t.Fatalf("got %d ops, want %d", len(plan.Ops), n)
	}
	if got := filepath.Base(plan.Ops[0].To); got != "01f00.dat" {
		t.Fatalf("first = %q, want 01f00.dat", got)
	}
	if got := filepath.Base(plan.Ops[n-1].To); got != "12f11.dat" {
		t.Fatalf("last = %q, want 12f11.dat", got)
	}
}

func TestBuildPlanBadRegex(t *testing.T) {
	dir := t.TempDir()
	if _, err := BuildPlan(dir, Options{RegexFrom: "["}); err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestApplyDryRunNoChanges(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "old.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := BuildPlan(dir, Options{Prefix: "new_"})
	if err != nil {
		t.Fatal(err)
	}
	if errs := plan.Apply(false); len(errs) != 0 {
		t.Fatalf("dry-run returned errors: %v", errs)
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("dry-run must not modify the filesystem")
	}
}

func TestApplyPerform(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "old.txt")
	dst := filepath.Join(dir, "new_old.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, _ := BuildPlan(dir, Options{Prefix: "new_"})
	if errs := plan.Apply(true); len(errs) != 0 {
		t.Fatalf("apply returned errors: %v", errs)
	}
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("expected renamed file %q: %v", dst, err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("source %q should no longer exist", src)
	}
}

func TestApplyCollision(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Both "a" and "b" collapse to "same.txt" via lower+replace.
	plan, _ := BuildPlan(dir, Options{Lower: true, ReplaceFrom: "a", ReplaceTo: ""})
	plan.Ops = []Op{
		{From: filepath.Join(dir, "a.txt"), To: filepath.Join(dir, "same.txt")},
		{From: filepath.Join(dir, "b.txt"), To: filepath.Join(dir, "same.txt")},
	}
	if errs := plan.Apply(true); len(errs) == 0 {
		t.Fatal("expected collision error, got none")
	}
}

func TestTransformLowerIncludesExt(t *testing.T) {
	got := transform("My Photo.PNG", 1, Options{Lower: true})
	if got != "my photo.png" {
		t.Fatalf("got %q, want %q", got, "my photo.png")
	}
}

func TestTransformNumberZeroPad(t *testing.T) {
	got := transform("shot.jpg", 1, Options{Number: true, Start: 1, width: 2})
	if got != "01shot.jpg" {
		t.Fatalf("got %q, want 01shot.jpg", got)
	}
}

func TestTransformReplaceAll(t *testing.T) {
	got := transform("a_b_c.txt", 1, Options{ReplaceFrom: "_", ReplaceTo: "-"})
	if got != "a-b-c.txt" {
		t.Fatalf("got %q, want a-b-c.txt", got)
	}
}
