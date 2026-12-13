package cmd

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

const modulePath = "github.com/hurstg02/adventOfCode2026"

var dayTmpl = template.Must(template.New("day").Parse(`package day{{.NN}}

import (
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register({{.N}}, Solution{}) }

func (Solution) Part1(input string) (string, error) {
	return "", solution.ErrNotImplemented
}

func (Solution) Part2(input string) (string, error) {
	return "", solution.ErrNotImplemented
}
`))

var testTmpl = template.Must(template.New("test").Parse(`package day{{.NN}}

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hurstg02/adventOfCode2026/internal/input"
)

const (
	wantPart1 = "" // fill in once the example answer is known
	wantPart2 = ""
)

func TestExample(t *testing.T) {
	in, err := input.Read({{.N}}, true)
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("no example for this day")
	}
	require.NoError(t, err)

	tests := []struct {
		name string
		fn   func(string) (string, error)
		want string
	}{
		{"part1", Solution{}.Part1, wantPart1},
		{"part2", Solution{}.Part2, wantPart2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == "" {
				t.Skip("expected answer not filled in yet")
			}
			got, err := tt.fn(in)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
`))

func newNewCmd() *cobra.Command {
	var force, noExample bool
	c := &cobra.Command{
		Use:   "new <day>",
		Short: "Scaffold a day package, its input files, and its registration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			day, err := parseDay(args[0])
			if err != nil {
				return err
			}
			root, err := repoRoot()
			if err != nil {
				return err
			}
			return scaffold(cmd, root, day, force, noExample)
		},
	}
	c.Flags().BoolVar(&force, "force", false, "overwrite an existing day package")
	c.Flags().BoolVar(&noExample, "no-example", false, "don't create an example input file")
	return c
}

func scaffold(cmd *cobra.Command, root string, day int, force, noExample bool) error {
	nn := fmt.Sprintf("%02d", day)
	pkgDir := filepath.Join(root, "internal", "days", "day"+nn)
	if _, err := os.Stat(pkgDir); err == nil && !force {
		return fmt.Errorf("%s already exists (use --force to overwrite)", pkgDir)
	}
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		return err
	}

	data := struct{ N, NN string }{fmt.Sprint(day), nn}
	files := map[string]*template.Template{
		"day" + nn + ".go":      dayTmpl,
		"day" + nn + "_test.go": testTmpl,
	}
	for name, tmpl := range files {
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(pkgDir, name), buf.Bytes(), 0o644); err != nil {
			return err
		}
	}

	// Input files: create empty placeholders, never truncate ones that already exist.
	names := []string{"day" + nn + ".txt"}
	if !noExample {
		names = append(names, "day"+nn+"_example.txt")
	}
	for _, name := range names {
		p := filepath.Join(root, "internal", "input", "data", name)
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
		} else if !os.IsExist(err) {
			return err
		}
	}

	if err := addImport(filepath.Join(root, "internal", "days", "days.go"), modulePath+"/internal/days/day"+nn); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "created day %d: internal/days/day%s, inputs in internal/input/data\n", day, nn)
	return nil
}

// addImport adds a blank import to days.go's import block, keeping it sorted and
// free of duplicates so re-running `new --force` is harmless.
func addImport(path, pkg string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(src)
	start := strings.Index(text, "import (")
	if start < 0 {
		return fmt.Errorf("%s: no `import (` block found", path)
	}
	bodyStart := start + len("import (")
	end := strings.Index(text[bodyStart:], ")")
	if end < 0 {
		return fmt.Errorf("%s: unterminated import block", path)
	}
	end += bodyStart

	var lines []string
	for _, l := range strings.Split(text[bodyStart:end], "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	entry := fmt.Sprintf("_ %q", pkg)
	if !slices.Contains(lines, entry) {
		lines = append(lines, entry)
	}
	slices.Sort(lines)

	out := text[:bodyStart] + "\n\t" + strings.Join(lines, "\n\t") + "\n" + text[end:]
	formatted, err := format.Source([]byte(out))
	if err != nil {
		return fmt.Errorf("%s: generated invalid Go: %w", path, err)
	}
	return os.WriteFile(path, formatted, 0o644)
}

func init() { rootCmd.AddCommand(newNewCmd()) }
