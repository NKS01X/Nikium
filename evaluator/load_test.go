package evaluator

import (
	"Nikium/lexer"
	"Nikium/parser"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadResolvesRelativeToSourceFile(t *testing.T) {
	project := t.TempDir()
	modules := filepath.Join(project, "modules")
	if err := os.Mkdir(modules, 0755); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		filepath.Join(project, "value.nik"):  `value = 20;`,
		filepath.Join(modules, "value.nik"):  `value = 22;`,
		filepath.Join(modules, "loader.nik"): `read_value = fn() { load "value.nik"; return value; };`,
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	input := `load "modules/loader.nik"; load "value.nik"; read_value() + value;`
	p := parser.NewWithSource(lexer.New(input), filepath.Join(project, "main.nik"))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	env := NewEnvironment()
	defer env.Destroy()

	testIntegerObject(t, Eval(program, env), 42)
}

func TestLoadBundledArrayutils(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("NIKIUM_PATH", "")

	for _, path := range []string{"arrayutils.nik", "stdlib/arrayutils.nik"} {
		t.Run(path, func(t *testing.T) {
			input := `load "` + path + `"; sum([1, 2, 3]);`
			p := parser.New(lexer.New(input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatal(p.Errors())
			}
			env := NewEnvironment()
			defer env.Destroy()

			testIntegerObject(t, Eval(program, env), 6)
		})
	}
}
