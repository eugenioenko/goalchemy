package catalog

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path"
	"strings"

	"github.com/eugenioenko/goalchemy/internal/contracts"
)

// stdPackages lists the standard packages behind the github.com/eugenioenko/goalchemy/lib
// aliases; contracts name their methods (sync.(Mutex).Lock) because alias
// methods keep the standard identity. Programs cannot import them.
var stdPackages = map[string]bool{"errors": true, "sync": true, "runtime": true, "context": true, "time": true}

// LibModule is the import path prefix of Goalchemy's own capability
// packages, whose Go source doubles as their declarations.
const LibModule = "github.com/eugenioenko/goalchemy/lib/"

// StdModule is the import path prefix of Goalchemy's standard packages. They
// are written in the Goalchemy subset and compiled with the program like
// module source instead of binding to native capability contracts.
const StdModule = "github.com/eugenioenko/goalchemy/std/"

// IsStd reports whether path is a standard package compiled as source.
func IsStd(path string) bool { return strings.HasPrefix(path, StdModule) }

// DeclarationModule is the module path under which specs/declarations lives.
const DeclarationModule = "github.com/eugenioenko/goalchemy/specs/declarations/"

// Resolver type-checks Go declaration packages from the catalog filesystem
// and returns their signatures in contract type syntax.
func Resolver(fsys fs.FS) contracts.SymbolResolver {
	fset := token.NewFileSet()
	loader := &declarationImporter{fsys: fsys, fset: fset, source: importer.ForCompiler(fset, "source", nil), cache: map[string]*types.Package{}}
	return func(symbol string) ([]string, []string, error) {
		i := strings.LastIndex(symbol, ".")
		if i < 0 {
			return nil, nil, fmt.Errorf("symbol %s is not package-qualified", symbol)
		}
		pkgPath, name := symbol[:i], symbol[i+1:]
		var pkg *types.Package
		if !strings.Contains(symbol, ".(") {
			var err error
			if pkg, err = loader.lookup(pkgPath); err != nil {
				return nil, nil, err
			}
		}
		if j := strings.Index(symbol, ".("); j > 0 {
			// Method: pkg.(Type).Method; the receiver is the first input.
			pkgPath = symbol[:j]
			rest := symbol[j+2:]
			k := strings.Index(rest, ").")
			if k < 0 {
				return nil, nil, fmt.Errorf("malformed method symbol %s", symbol)
			}
			typeName, method := rest[:k], rest[k+2:]
			pkg, err := loader.lookup(pkgPath)
			if err != nil {
				return nil, nil, err
			}
			tn, ok := pkg.Scope().Lookup(typeName).(*types.TypeName)
			if !ok {
				return nil, nil, fmt.Errorf("%s is not a type in %s", typeName, pkgPath)
			}
			var lookIn types.Type = types.NewPointer(tn.Type())
			if types.IsInterface(tn.Type()) {
				lookIn = tn.Type()
			}
			obj, _, _ := types.LookupFieldOrMethod(lookIn, true, pkg, method)
			fn, ok := obj.(*types.Func)
			if !ok {
				return nil, nil, fmt.Errorf("%s has no method %s", typeName, method)
			}
			sig := fn.Signature()
			recv := []string{TypeString(sig.Recv().Type())}
			return append(recv, tupleTypes(sig.Params())...), tupleTypes(sig.Results()), nil
		}
		switch o := pkg.Scope().Lookup(name).(type) {
		case *types.Func:
			sig := o.Signature()
			return tupleTypes(sig.Params()), tupleTypes(sig.Results()), nil
		case *types.Var:
			return nil, []string{TypeString(o.Type())}, nil
		}
		return nil, nil, fmt.Errorf("%s is not a declared function or variable", symbol)
	}
}

// Resolve dependencies between capability declarations from the same
// catalog, independent of the Go module in the caller's current directory.
type declarationImporter struct {
	fsys   fs.FS
	fset   *token.FileSet
	source types.Importer
	cache  map[string]*types.Package
}

func (d *declarationImporter) Import(name string) (*types.Package, error) {
	if strings.HasPrefix(name, LibModule) || strings.HasPrefix(name, DeclarationModule) {
		return d.lookup(name)
	}
	return d.source.Import(name)
}

func (d *declarationImporter) lookup(name string) (*types.Package, error) {
	if pkg, ok := d.cache[name]; ok {
		if pkg == nil {
			return nil, fmt.Errorf("declaration import cycle involving %s", name)
		}
		return pkg, nil
	}
	var dir string
	switch {
	case strings.HasPrefix(name, DeclarationModule):
		dir = "specs/declarations/" + strings.TrimPrefix(name, DeclarationModule)
	case strings.HasPrefix(name, LibModule):
		dir = "lib/" + strings.TrimPrefix(name, LibModule)
	case stdPackages[name]:
		return d.source.Import(name)
	default:
		return nil, fmt.Errorf("package %s is neither standard nor under %s or %s", name, DeclarationModule, LibModule)
	}
	d.cache[name] = nil
	pkg, err := d.checkDir(dir, name)
	if err != nil {
		delete(d.cache, name)
		return nil, err
	}
	d.cache[name] = pkg
	return pkg, nil
}

// TypeString renders a type in contract syntax: package-qualified by name.
func TypeString(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}

func tupleTypes(t *types.Tuple) []string {
	out := make([]string, t.Len())
	for i := range out {
		out[i] = TypeString(t.At(i).Type())
	}
	return out
}

func (d *declarationImporter) checkDir(dir, pkgPath string) (*types.Package, error) {
	entries, err := fs.ReadDir(d.fsys, dir)
	if err != nil {
		return nil, err
	}
	fset := d.fset
	var files []*ast.File
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := fs.ReadFile(d.fsys, path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, path.Join(dir, e.Name()), src, 0)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	conf := types.Config{Importer: d, GoVersion: "go1.25"}
	return conf.Check(pkgPath, fset, files, nil)
}
