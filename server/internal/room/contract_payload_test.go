package room

// Payload contract: for every command in protocol.ts `Commands`, the struct the
// server decodes in Room.handle (and in the hub, for ping) must have the same
// field names and types. The decode structs are anonymous, so this reads them
// from the Go source with go/ast instead of asking for production refactors.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type goField struct {
	key   string // json name, or the Go name when untagged (JSON matching is case-insensitive)
	ts    string // expected TS type; empty when sub is set
	sub   *ast.StructType
	slice bool
}

func parseGo(t *testing.T, path string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, readFile(t, path), 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return f
}

func goKind(e ast.Expr, locals map[string]*ast.StructType) (ts string, sub *ast.StructType, slice bool) {
	switch v := e.(type) {
	case *ast.Ident:
		switch v.Name {
		case "string":
			return "string", nil, false
		case "bool":
			return "boolean", nil, false
		case "int", "int8", "int16", "int32", "int64", "float32", "float64":
			return "number", nil, false
		}
		if s, ok := locals[v.Name]; ok {
			return "", s, false
		}
	case *ast.ArrayType:
		ts, sub, _ = goKind(v.Elt, locals)
		if sub != nil {
			return "", sub, true
		}
		return ts + "[]", nil, false
	}
	return "?unsupported", nil, false
}

func structFields(st *ast.StructType, locals map[string]*ast.StructType) []goField {
	var out []goField
	for _, f := range st.Fields.List {
		ts, sub, slice := goKind(f.Type, locals)
		tag := ""
		if f.Tag != nil {
			raw, _ := strconv.Unquote(f.Tag.Value)
			tag, _, _ = strings.Cut(reflect.StructTag(raw).Get("json"), ",")
		}
		for _, n := range f.Names {
			key := tag
			if key == "" {
				key = n.Name
			}
			out = append(out, goField{key: key, ts: ts, sub: sub, slice: slice})
		}
	}
	return out
}

// decodeTarget finds the payload struct decoded inside one case clause.
func decodeTarget(body []ast.Stmt) (*ast.StructType, map[string]*ast.StructType) {
	locals := map[string]*ast.StructType{}
	var target ast.Expr
	for _, s := range body {
		ast.Inspect(s, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.TypeSpec:
				if st, ok := v.Type.(*ast.StructType); ok {
					locals[v.Name.Name] = st
				}
			case *ast.IndexExpr:
				if id, ok := v.X.(*ast.Ident); ok && id.Name == "decode" && target == nil {
					target = v.Index
				}
			}
			return true
		})
	}
	switch v := target.(type) {
	case *ast.StructType:
		return v, locals
	case *ast.Ident:
		return locals[v.Name], locals
	}
	return nil, locals
}

// serverPayloads maps command name -> decoded struct fields (nil = no payload).
func serverPayloads(t *testing.T) (map[string][]goField, map[string]bool) {
	t.Helper()
	f := parseGo(t, "room.go")
	out := map[string][]goField{}
	found := map[string]bool{}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || (fd.Name.Name != "handle" && fd.Name.Name != "playbackCommand") {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			sw, ok := n.(*ast.SwitchStmt)
			if !ok {
				return true
			}
			sel, ok := sw.Tag.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Type" {
				return true
			}
			for _, c := range sw.Body.List {
				cc := c.(*ast.CaseClause)
				for _, e := range cc.List {
					lit, ok := e.(*ast.BasicLit)
					if !ok {
						continue
					}
					name, _ := strconv.Unquote(lit.Value)
					found[name] = true
					if st, locals := decodeTarget(cc.Body); st != nil {
						out[name] = structFields(st, locals)
					}
				}
			}
			return false
		})
	}
	if len(found) == 0 {
		t.Fatal("room.go: switch env.Type in handle() not found")
	}
	return out, found
}

// hubPing reads the anonymous struct the hub decodes for ping.
func hubPing(t *testing.T) []goField {
	t.Helper()
	f := parseGo(t, hubGo)
	var out []goField
	ast.Inspect(f, func(n ast.Node) bool {
		ifs, ok := n.(*ast.IfStmt)
		if !ok || !strings.Contains(exprString(ifs.Cond), `"ping"`) {
			return true
		}
		ast.Inspect(ifs.Body, func(m ast.Node) bool {
			if st, ok := m.(*ast.StructType); ok && out == nil {
				out = structFields(st, nil)
			}
			return true
		})
		return false
	})
	if out == nil {
		t.Fatal("hub.go: ping payload struct not found")
	}
	return out
}

func exprString(e ast.Expr) string {
	var b strings.Builder
	ast.Inspect(e, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.BasicLit:
			b.WriteString(v.Value)
		case *ast.Ident:
			b.WriteString(v.Name + " ")
		}
		return true
	})
	return b.String()
}

// tsPayloads maps command name -> payload fields (nil = `undefined`).
func tsPayloads(t *testing.T, src string) map[string]map[string]string {
	t.Helper()
	body := tsBlock(t, src, "export interface Commands {", "\n}")
	out := map[string]map[string]string{}
	line := regexp.MustCompile(`(?m)^  '?([\w.]+)'?: (.+)$`)
	field := regexp.MustCompile(`^(\w+)\??: (.+)$`)
	for _, m := range line.FindAllStringSubmatch(body, -1) {
		raw := strings.TrimSpace(m[2])
		if raw == "undefined" {
			out[m[1]] = nil
			continue
		}
		raw = strings.TrimSuffix(strings.TrimPrefix(raw, "{"), "}")
		fields := map[string]string{}
		for _, part := range strings.Split(raw, ";") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			fm := field.FindStringSubmatch(part)
			if fm == nil {
				t.Fatalf("protocol.ts: cannot parse %q payload part %q", m[1], part)
			}
			fields[fm[1]] = strings.TrimSpace(fm[2])
		}
		out[m[1]] = fields
	}
	return out
}

func compareFields(t *testing.T, label string, goF []goField, tsF map[string]string, src string) {
	t.Helper()
	used := map[string]bool{}
	for _, g := range goF {
		var tsKey, tsT string
		for k, v := range tsF {
			if strings.EqualFold(k, g.key) {
				tsKey, tsT = k, v
				break
			}
		}
		if tsKey == "" {
			t.Errorf("%s: server decodes %q but protocol.ts has no such field", label, g.key)
			continue
		}
		used[tsKey] = true
		if g.sub != nil {
			if !strings.HasSuffix(tsT, "[]") || !g.slice {
				t.Errorf("%s.%s: server decodes a struct slice, protocol.ts has %q", label, tsKey, tsT)
				continue
			}
			elem := strings.TrimSuffix(tsT, "[]")
			compareFields(t, label+"."+tsKey+"[]", structFields(g.sub, nil), tsFields(t, src, elem), src)
			continue
		}
		if tsT != g.ts && !(g.ts == "string" && (tsT == "LockKey" || tsT == "LyricsMode" || tsT == "ChannelSort")) {
			t.Errorf("%s.%s: protocol.ts has %q, server decodes %q", label, tsKey, tsT, g.ts)
		}
	}
	for k := range tsF {
		if !used[k] {
			t.Errorf("%s: protocol.ts declares %q but the server never decodes it", label, k)
		}
	}
}

func TestContractCommandPayloads(t *testing.T) {
	src := readFile(t, protocolTS)
	ts := tsPayloads(t, src)
	srv, _ := serverPayloads(t)
	srv["ping"] = hubPing(t)

	for name, tsF := range ts {
		t.Run(name, func(t *testing.T) {
			goF, decodes := srv[name]
			switch {
			case tsF == nil && decodes:
				t.Errorf("protocol.ts says %q has no payload, but the server decodes one", name)
			case tsF != nil && !decodes:
				t.Errorf("protocol.ts gives %q a payload, but the server decodes none", name)
			case tsF != nil:
				compareFields(t, name, goF, tsF, src)
			}
		})
	}
	for name := range srv {
		if _, ok := ts[name]; !ok {
			t.Errorf("server decodes %q but protocol.ts Commands lacks it", name)
		}
	}
}

// Fail loudly if the AST walk silently finds nothing, so the test cannot go
// green by checking zero commands.
func TestContractPayloadsFound(t *testing.T) {
	srv, found := serverPayloads(t)
	if len(found) < 20 || len(srv) < 15 {
		t.Fatalf("expected the full handle() switch, got %d cases and %d payloads", len(found), len(srv))
	}
}
