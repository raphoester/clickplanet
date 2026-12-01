package arrows

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	modulePackage = regexp.MustCompile(`/internal/([a-z]+)(?:/|$)`)
	protoPackage  = regexp.MustCompile(`/generated/proto/([a-z]+)/v1(?:/|$)`)
	sharedKernels = map[string]string{"cpflags": "flags"}
	errLoad       = errors.New("the code does not load")
)

type reading struct {
	fset  *token.FileSet
	rpcs  map[*types.TypeName]string
	items map[[3]string]*cpcolls.Set[string]
	uses  map[[2]string]*cpcolls.Set[string]
}

func Read(dir string) (Map, error) {
	modules, err := modulesIn(filepath.Join(dir, "internal"))
	if err != nil {
		return Map{}, err
	}
	config := &packages.Config{
		Dir:  dir,
		Fset: token.NewFileSet(),
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedImports | packages.NeedDeps,
	}
	loaded, err := packages.Load(config, "./internal/...", "./generated/proto/...")
	if err != nil {
		return Map{}, fmt.Errorf("failed to load %s: %w", dir, err)
	}
	if count := packages.PrintErrors(loaded); count > 0 {
		return Map{}, fmt.Errorf("%w: %d errors in %s", errLoad, count, dir)
	}
	r := reading{
		fset:  config.Fset,
		rpcs:  rpcsOf(loaded),
		items: map[[3]string]*cpcolls.Set[string]{},
		uses:  map[[2]string]*cpcolls.Set[string]{},
	}
	for _, p := range loaded {
		r.readPackage(p)
	}
	return Map{Modules: modules, Arrows: r.arrows()}, nil
}

func modulesIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to list the modules: %w", err)
	}
	var modules []string
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "shared" {
			modules = append(modules, entry.Name())
		}
	}
	return modules, nil
}

func rpcsOf(loaded []*packages.Package) map[*types.TypeName]string {
	rpcs := map[*types.TypeName]string{}
	packages.Visit(loaded, nil, func(p *packages.Package) {
		if !strings.HasSuffix(p.PkgPath, "v1connect") || p.Types == nil {
			return
		}
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			client, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || !strings.HasSuffix(name, "ServiceClient") {
				continue
			}
			methods, ok := client.Type().Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for method := range methods.Methods() {
				signature, ok := method.Type().(*types.Signature)
				if !ok || signature.Params().Len() < 2 || signature.Results().Len() < 1 {
					continue
				}
				rpc := strings.TrimSuffix(name, "Client") + "/" + method.Name()
				for _, message := range []types.Type{signature.Params().At(1).Type(), signature.Results().At(0).Type()} {
					if typeName := wrappedMessage(message); typeName != nil {
						rpcs[typeName] = rpc
					}
				}
			}
		}
	})
	return rpcs
}

func wrappedMessage(t types.Type) *types.TypeName {
	pointer, ok := t.(*types.Pointer)
	if !ok {
		return nil
	}
	wrapper, ok := pointer.Elem().(*types.Named)
	if !ok || wrapper.TypeArgs().Len() == 0 {
		return nil
	}
	message, ok := types.Unalias(wrapper.TypeArgs().At(0)).(*types.Named)
	if !ok {
		return nil
	}
	return message.Obj()
}

func (r reading) readPackage(p *packages.Package) {
	match := modulePackage.FindStringSubmatch(p.PkgPath)
	if match == nil || match[1] == "shared" {
		return
	}
	module := match[1]
	for _, file := range p.Syntax {
		for _, imported := range file.Imports {
			path := strings.Trim(imported.Path.Value, `"`)
			if owner, ok := sharedKernels[filepath.Base(path)]; ok && strings.Contains(path, "/internal/shared/") && owner != module {
				r.add(module, owner, Shared, filepath.Base(path))
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.Ident:
				r.readUse(module, p.TypesInfo, node)
			case *ast.CallExpr:
				r.readSubscription(module, p.TypesInfo, node)
			}
			return true
		})
	}
}

func (r reading) readUse(module string, info *types.Info, ident *ast.Ident) {
	typeName, ok := info.Uses[ident].(*types.TypeName)
	if !ok {
		return
	}
	owner, ok := ownerOf(typeName)
	if !ok || owner == module || strings.Contains(typeName.Name(), "_") {
		return
	}
	if rpc, ok := r.rpcs[typeName]; ok {
		r.add(module, owner, Calls, rpc)
		return
	}
	if r.declaredIn(typeName) == "commands.pb.go" {
		r.add(module, owner, Commands, typeName.Name())
		return
	}
	pair := [2]string{module, owner}
	if r.uses[pair] == nil {
		r.uses[pair] = cpcolls.NewSet[string]()
	}
	r.uses[pair].Add(typeName.Name())
}

func (r reading) readSubscription(module string, info *types.Info, call *ast.CallExpr) {
	ident := calledIdent(call.Fun)
	if ident == nil {
		return
	}
	function, ok := info.Uses[ident].(*types.Func)
	if !ok || function.Pkg() == nil || !strings.HasSuffix(function.Pkg().Path(), "/internal/shared/cpredis") || !strings.HasPrefix(function.Name(), "Subscribe") {
		return
	}
	instance, ok := info.Instances[ident]
	if !ok || instance.TypeArgs.Len() == 0 {
		return
	}
	event := instance.TypeArgs.At(0)
	if pointer, ok := event.(*types.Pointer); ok {
		event = pointer.Elem()
	}
	named, ok := types.Unalias(event).(*types.Named)
	if !ok {
		return
	}
	owner, ok := ownerOf(named.Obj())
	if !ok || owner == module || r.declaredIn(named.Obj()) == "commands.pb.go" {
		return
	}
	r.add(module, owner, Hears, named.Obj().Name())
}

func calledIdent(fun ast.Expr) *ast.Ident {
	switch fun := fun.(type) {
	case *ast.SelectorExpr:
		return fun.Sel
	case *ast.IndexExpr:
		return calledIdent(fun.X)
	case *ast.IndexListExpr:
		return calledIdent(fun.X)
	case *ast.Ident:
		return fun
	default:
		return nil
	}
}

func ownerOf(typeName *types.TypeName) (string, bool) {
	if typeName.Pkg() == nil {
		return "", false
	}
	match := protoPackage.FindStringSubmatch(typeName.Pkg().Path())
	if match == nil {
		return "", false
	}
	return match[1], true
}

func (r reading) declaredIn(typeName *types.TypeName) string {
	return filepath.Base(r.fset.Position(typeName.Pos()).Filename)
}

func (r reading) add(from, to string, kind Kind, item string) {
	key := [3]string{from, to, string(kind)}
	if r.items[key] == nil {
		r.items[key] = cpcolls.NewSet[string]()
	}
	r.items[key].Add(item)
}

func (r reading) arrows() []Arrow {
	linked := cpcolls.NewSet[[2]string]()
	for key := range r.items {
		linked.Add([2]string{key[0], key[1]})
	}
	for pair, names := range r.uses {
		if linked.Contains(pair) {
			continue
		}
		names.ForEach(func(name string) { r.add(pair[0], pair[1], Speaks, name) })
	}
	arrows := make([]Arrow, 0, len(r.items))
	for key, items := range r.items {
		names := make([]string, 0, items.Len())
		items.ForEach(func(item string) { names = append(names, item) })
		slices.Sort(names)
		arrows = append(arrows, Arrow{From: key[0], To: key[1], Kind: Kind(key[2]), Items: names})
	}
	return sorted(arrows)
}
