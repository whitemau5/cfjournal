package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd <new|save> [flags]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "new":
		runNew(os.Args[2:])
	case "newc":
		/**
		* newc is to start a classic template that takes the test case
		* inputs directly rather than the number of the test cases first.
		 */
		runNewClassic(os.Args[2:])
	case "save":
		runSave(os.Args[2:])
	default:
		fmt.Println("unknown command:", os.Args[1])
		os.Exit(1)
	}
}

func runNew(args []string) {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	tmpl := fs.String("template", "", "path to the template file (default: <root>/utils/template.txt)")
	out := fs.String("out", "", "file to overwrite (default: <root>/main.go)")
	fs.Parse(args)

	if *tmpl == "" || *out == "" {
		root := mustFindRoot()
		if *tmpl == "" {
			*tmpl = filepath.Join(root, "utils", "template.txt")
		}
		if *out == "" {
			*out = filepath.Join(root, "main.go")
		}
	}

	if err := generate(*tmpl, *out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("generated", *out)
}

func runNewClassic(args []string) {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	tmpl := fs.String("classic", "", "path to the template file (default: <root>/utils/classic.txt)")
	out := fs.String("out", "", "file to overwrite (default: <root>/main.go)")
	fs.Parse(args)

	if *tmpl == "" || *out == "" {
		root := mustFindRoot()
		if *tmpl == "" {
			*tmpl = filepath.Join(root, "utils", "classic.txt")
		}
		if *out == "" {
			*out = filepath.Join(root, "main.go")
		}
	}

	if err := generate(*tmpl, *out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("generated", *out)
}

func generate(templatePath, outPath string) error {
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("reading template: %w", err)
	}

	header := fmt.Sprintf("// Generated at: %s\n",
		time.Now().Format("2006-01-02 15:04:05 -07:00"))

	data := append([]byte(header), content...)

	if err := os.WriteFile(outPath, data, 0644); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}

func runSave(args []string) {
	fs := flag.NewFlagSet("save", flag.ExitOnError)
	link := fs.String("link", "", "problem link")
	name := fs.String("name", "", "problem name")
	notes := fs.String("notes", "", "notes about the problem")
	src := fs.String("src", "", "file to save (default: <root>/main.go)")
	fs.Parse(args)

	root := mustFindRoot()
	if *src == "" {
		*src = filepath.Join(root, "main.go")
	}

	dest, err := save(root, *src, *link, *name, *notes)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("saved", dest)
}

func save(root, src, link, name, notes string) (string, error) {
	code, err := os.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", src, err)
	}

	now := time.Now()
	dir := filepath.Join(root, "sessions", now.Format("2006-01-02"))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("creating session folder: %w", err)
	}

	n, err := nextProblemNumber(dir)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(dir, fmt.Sprintf("problem_%d.go", n))

	safe := func(s string) string { return strings.ReplaceAll(s, "*/", "* /") }

	header := fmt.Sprintf(`//go:build ignore

/**
* Problem link: %s
* Problem name: %s
* Saved at: %s
* Notes: %s
* Thinking time: %s
* Implementation time: %s
 */

`, safe(link), safe(name),
		now.Format("2006-01-02 15:04:05 -07:00"),
		strings.ReplaceAll(safe(notes), "\n", "\n*        "), "", "")

	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return "", fmt.Errorf("creating %s: %w", dest, err)
	}
	defer f.Close()

	if _, err := f.WriteString(header); err != nil {
		return "", err
	}
	if _, err := f.Write(code); err != nil {
		return "", err
	}
	return dest, nil
}

func nextProblemNumber(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	max := 0
	for _, e := range entries {
		fn := e.Name()
		if !strings.HasPrefix(fn, "problem_") || !strings.HasSuffix(fn, ".go") {
			continue
		}
		num := strings.TrimSuffix(strings.TrimPrefix(fn, "problem_"), ".go")
		if n, err := strconv.Atoi(num); err == nil && n > max {
			max = n
		}
	}
	return max + 1, nil
}

func mustFindRoot() string {
	root, err := findProjectRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	return root
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found; run this inside your project")
		}
		dir = parent
	}
}
