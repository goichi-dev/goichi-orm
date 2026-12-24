// Command ormvet reports queries of goichi-orm whose next step is thrown away:
//
//	q := db.From[Patient]().Where("hosp = ?", hosp)
//	q.Eq("id", 3)    // reported: q is not changed, so this adds nothing
//	q.Delete(ctx)
//
// It takes packages as go vet does and ends with an error when it finds one:
//
//	go get -tool github.com/goichi-dev/goichi-orm/cmd/ormvet
//	go tool ormvet ./...
//
// It is a -vettool of go vet, which gives it the files, test files included,
// and keeps the results of packages that did not change.
package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
)

const ormPath = "github.com/goichi-dev/goichi-orm"

type config struct {
	Compiler                  string
	ImportPath                string
	GoVersion                 string
	GoFiles                   []string
	ImportMap                 map[string]string
	PackageFile               map[string]string
	VetxOnly                  bool
	VetxOutput                string
	SucceedOnTypecheckFailure bool
}

func main() {
	args := os.Args[1:]
	switch {
	case len(args) == 1 && args[0] == "-V=full":
		exitOn(printVersion())
	case len(args) == 1 && args[0] == "-flags":
		fmt.Println("[]")
	case len(args) > 0 && strings.HasSuffix(args[len(args)-1], ".cfg"):
		found, err := checkUnit(args[len(args)-1])
		exitOn(err)
		for _, f := range found {
			fmt.Fprintln(os.Stderr, f)
		}
		if len(found) > 0 {
			os.Exit(1)
		}
	default:
		os.Exit(runVet(args))
	}
}

func exitOn(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "ormvet:", err)
		os.Exit(1)
	}
}

// printVersion gives go vet the key of its cache: the hash of this program.
func printVersion() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	f, err := os.Open(self)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	fmt.Printf("ormvet version devel buildID=%x\n", h.Sum(nil))
	return nil
}

func runVet(args []string) int {
	self, err := os.Executable()
	exitOn(err)
	cmd := exec.Command("go", append([]string{"vet", "-vettool=" + self}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return max(exit.ExitCode(), 1)
	}
	exitOn(err)
	return 0
}

// checkUnit checks the one package that go vet describes in a file.
func checkUnit(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if cfg.VetxOutput != "" {
		if err := os.WriteFile(cfg.VetxOutput, nil, 0o666); err != nil {
			return nil, err
		}
	}
	if cfg.VetxOnly {
		return nil, nil
	}
	found, err := check(cfg)
	if err != nil && cfg.SucceedOnTypecheckFailure {
		return nil, nil
	}
	return found, err
}

func check(cfg config) ([]string, error) {
	fset := token.NewFileSet()
	files := make([]*ast.File, len(cfg.GoFiles))
	for i, name := range cfg.GoFiles {
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files[i] = f
	}
	exports := importer.ForCompiler(fset, cfg.Compiler, func(path string) (io.ReadCloser, error) {
		file, ok := cfg.PackageFile[path]
		if !ok {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(file)
	})
	conf := types.Config{
		GoVersion: cfg.GoVersion,
		Sizes:     types.SizesFor(cfg.Compiler, cmp.Or(os.Getenv("GOARCH"), runtime.GOARCH)),
		Importer: importFunc(func(path string) (*types.Package, error) {
			if path == "unsafe" {
				return types.Unsafe, nil
			}
			if to, ok := cfg.ImportMap[path]; ok {
				path = to
			}
			return exports.Import(path)
		}),
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := conf.Check(cfg.ImportPath, fset, files, info); err != nil {
		return nil, err
	}
	var found []string
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			var call ast.Expr
			switch s := n.(type) {
			case *ast.ExprStmt:
				call = s.X
			case *ast.GoStmt:
				call = s.Call
			case *ast.DeferStmt:
				call = s.Call
			default:
				return true
			}
			if name := step(info.TypeOf(call)); name != "" && called(call) != "New" {
				found = append(found, fmt.Sprintf("%s: the orm.%s that %s returns is thrown away, so the call changes nothing; keep it, as in q = q.Where(...)", fset.Position(call.Pos()), name, called(call)))
			}
			return true
		})
	}
	return found, nil
}

type importFunc func(path string) (*types.Package, error)

func (f importFunc) Import(path string) (*types.Package, error) { return f(path) }

// step names the type of the orm that a call returns and is worth nothing when
// it is not kept, or is empty.
func step(t types.Type) string {
	if t == nil {
		return ""
	}
	want := []string{"Table", "Order"}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t, want = p.Elem(), []string{"DB"}
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != ormPath {
		return ""
	}
	if name := named.Obj().Name(); slices.Contains(want, name) {
		return name
	}
	return ""
}

func called(e ast.Expr) string {
	if call, ok := ast.Unparen(e).(*ast.CallExpr); ok {
		switch f := ast.Unparen(call.Fun).(type) {
		case *ast.SelectorExpr:
			return f.Sel.Name
		case *ast.Ident:
			return f.Name
		}
	}
	return "this"
}
