package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The structs in lib/types/types.gen.go are generated from spec/openapi.yaml,
// but the JSON they put on the wire is decided by the struct tags. A
// tag that drifts from the spec (a renamed property, a required property
// that gained omitempty, an optional one that lost it) compiles and passes
// type checks, yet sends or drops the wrong field. This file compares every
// schema's properties with the tags of the Go struct of the same name.
//
// The rule for each property is:
//
//   - the struct has a field whose json tag name equals the property name;
//   - the tag has omitempty if and only if the property is not in the
//     schema's required list;
//   - the struct has no json tag the schema does not list.
//
// A json:"-" tag is not skipped: it is reported like any other tag the schema
// does not list. No such fields exist today. No schema declares a schema-valued
// additionalProperties (a map-valued catch-all) today; one that did would need
// this test extended.
//
// Nested inline objects are checked recursively. A property whose schema is an
// inline object with its own properties (possibly wrapped in an array, or in
// anyOf/oneOf with a null member) is generated as an anonymous struct, and it
// is compared under a path such as CreateEndpointRequest.workers.idleTimeout.
// A property that is a $ref to another schema is generated as that schema's
// named type and is checked as its own struct, so it is not followed here.
//
// A schema with x-go-type is generated as an alias of another Go type. Its own
// top-level tags are compared with the target struct, but its nested inline
// objects are not: they only tighten validation and are not what the Go type is
// built from.
//
// Nullable properties (type: [T, "null"] or anyOf: [T, null]) follow the same
// rule as any other property: nullability does not change whether the tag has
// omitempty, only the required list does.
//
// Not compared, because there is no property list to compare against:
//
//   - schemas without properties after merging allOf (plain scalars, enums,
//     arrays, maps, and unions that are only oneOf/anyOf). Their Go types are
//     not structs of tagged fields; the union types wrap a raw JSON value in
//     an unexported field and have custom marshalers.
//
// A schema that has properties but whose Go type is neither a struct nor an
// alias of one, or is missing altogether, is reported rather than skipped,
// unless it is listed in untaggedSchemas with a reason.

// untaggedSchemas lists schemas that have properties but whose Go type cannot
// be compared field by field. Each entry needs a one-line reason. It is empty
// as long as every such schema is a struct or an alias of one.
var untaggedSchemas = map[string]string{}

const (
	specFile    = "../spec/openapi.yaml"
	typesGoFile = "../lib/types/types.gen.go"
)

type tagStats struct {
	structs int // named schemas compared, aliases included
	nested  int // anonymous inline structs compared
}

func TestJSONTagsMatchSpec(t *testing.T) {
	spec, err := os.ReadFile(specFile)
	if err != nil {
		t.Fatal(err)
	}
	goSrc, err := os.ReadFile(typesGoFile)
	if err != nil {
		t.Fatal(err)
	}
	problems, stats, err := checkJSONTags(spec, goSrc)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("checked %d structs and %d nested inline structs", stats.structs, stats.nested)
	if stats.structs == 0 {
		t.Fatal("no struct was checked; the spec or the generated file was not read as expected")
	}
	if len(problems) > 0 {
		t.Errorf("%d json tag problems:\n%s", len(problems), strings.Join(problems, "\n"))
	}
}

// jsonTagProblems compares the json tags of the structs in goSrc with the
// schemas in spec and returns the mismatches, sorted.
func jsonTagProblems(spec, goSrc []byte) ([]string, error) {
	problems, _, err := checkJSONTags(spec, goSrc)
	return problems, err
}

func checkJSONTags(spec, goSrc []byte) ([]string, tagStats, error) {
	var stats tagStats
	var doc struct {
		Components struct {
			Schemas map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		return nil, stats, fmt.Errorf("parse spec: %w", err)
	}
	schemas := doc.Components.Schemas

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "types.gen.go", goSrc, parser.SkipObjectResolution)
	if err != nil {
		return nil, stats, fmt.Errorf("parse Go source: %w", err)
	}
	types := map[string]*ast.TypeSpec{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, sp := range gd.Specs {
			ts := sp.(*ast.TypeSpec)
			types[ts.Name.Name] = ts
		}
	}

	c := &tagChecker{schemas: schemas, types: types}
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		props, required := c.properties(schemas[name], 0)
		if len(props) == 0 {
			continue
		}
		if _, ok := untaggedSchemas[name]; ok {
			continue
		}
		st, err := c.structOf(name)
		if err != nil {
			c.problemf("%s: %v", name, err)
			continue
		}
		stats.structs++
		// x-go-type replaces the generated type with another type (for example
		// ClusterMounts). The spec side then only tightens validation, for example
		// by restating an inline object with a minLength, so its nested
		// shapes are not what the Go type is built from. The top-level tags
		// are still compared; the target struct is checked under its own name.
		_, override := schemas[name].(map[string]any)["x-go-type"]
		c.compare(name, props, required, st, &stats, !override)
	}
	sort.Strings(c.problems)
	return c.problems, stats, nil
}

type tagChecker struct {
	schemas  map[string]any
	types    map[string]*ast.TypeSpec
	problems []string
}

func (c *tagChecker) problemf(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

// structOf finds the Go struct for a schema name, following type aliases such
// as `type ClusterMounts = BaseMounts` to their target.
func (c *tagChecker) structOf(name string) (*ast.StructType, error) {
	seen := map[string]bool{}
	cur := name
	for {
		ts, ok := c.types[cur]
		if !ok {
			if cur == name {
				return nil, fmt.Errorf("schema has properties but there is no Go type of that name")
			}
			return nil, fmt.Errorf("alias target %s is not declared in the Go source", cur)
		}
		if seen[cur] {
			return nil, fmt.Errorf("alias cycle at %s", cur)
		}
		seen[cur] = true
		switch typ := ts.Type.(type) {
		case *ast.StructType:
			return typ, nil
		case *ast.Ident:
			if ts.Assign.IsValid() {
				cur = typ.Name
				continue
			}
		}
		return nil, fmt.Errorf("schema has properties but its Go type %s is not a struct or an alias of one (add it to untaggedSchemas with a reason only if it cannot be compared)", cur)
	}
}

// resolve follows $ref chains to the referenced schema.
func (c *tagChecker) resolve(node any) any {
	for range 64 {
		m, ok := node.(map[string]any)
		if !ok {
			return node
		}
		ref, ok := m["$ref"].(string)
		if !ok {
			return node
		}
		next, ok := c.schemas[ref[strings.LastIndex(ref, "/")+1:]]
		if !ok {
			return node
		}
		node = next
	}
	return node
}

// properties returns the merged properties and required names of a schema,
// following $ref and merging allOf members.
func (c *tagChecker) properties(node any, depth int) (map[string]any, map[string]bool) {
	props := map[string]any{}
	required := map[string]bool{}
	m, ok := c.resolve(node).(map[string]any)
	if !ok || depth > 32 {
		return props, required
	}
	if all, ok := m["allOf"].([]any); ok {
		for _, member := range all {
			p, r := c.properties(member, depth+1)
			for k, v := range p {
				props[k] = v
			}
			for k := range r {
				required[k] = true
			}
		}
	}
	if own, ok := m["properties"].(map[string]any); ok {
		for k, v := range own {
			props[k] = v
		}
	}
	if req, ok := m["required"].([]any); ok {
		for _, r := range req {
			if s, ok := r.(string); ok {
				required[s] = true
			}
		}
	}
	return props, required
}

// inlineObject unwraps array items and single-variant anyOf/oneOf (the
// [X, null] shape) from a property schema and returns the object schema that
// the generator emits as an anonymous struct. With followRefs false, a $ref
// stops the unwrapping, because a referenced schema becomes a named type.
func (c *tagChecker) inlineObject(node any, followRefs bool) (any, bool) {
	for range 32 {
		m, ok := node.(map[string]any)
		if !ok {
			return nil, false
		}
		if _, isRef := m["$ref"]; isRef {
			if !followRefs {
				return nil, false
			}
			next := c.resolve(node)
			if reflect.DeepEqual(next, node) {
				return nil, false
			}
			node = next
			continue
		}
		for _, key := range []string{"anyOf", "oneOf"} {
			variants, ok := m[key].([]any)
			if !ok {
				continue
			}
			var rest []any
			for _, v := range variants {
				if vm, ok := v.(map[string]any); ok && vm["type"] == "null" {
					continue
				}
				rest = append(rest, v)
			}
			if len(rest) != 1 {
				return nil, false
			}
			node = rest[0]
			goto next
		}
		if items, ok := m["items"]; ok {
			node = items
			continue
		}
		if !followRefs && onlyRefMembers(m) {
			return nil, false
		}
		if props, _ := c.properties(m, 0); len(props) > 0 {
			return m, true
		}
		return nil, false
	next:
	}
	return nil, false
}

// onlyRefMembers reports whether a schema is a wrapper around named schemas:
// no properties of its own and an allOf made only of $refs. This is a heuristic
// that matches how the generator treats such properties today (the referenced
// named type is used, for example for Pod.ssh and Pod.gpu). A property written
// as allOf: [$ref, {description: ...}] has a non-ref member and would be
// treated as an inline object, so if the generator ever differs the check
// reports it rather than passing silently.
func onlyRefMembers(m map[string]any) bool {
	if _, own := m["properties"]; own {
		return false
	}
	all, ok := m["allOf"].([]any)
	if !ok || len(all) == 0 {
		return false
	}
	for _, member := range all {
		mm, ok := member.(map[string]any)
		if !ok {
			return false
		}
		if _, isRef := mm["$ref"]; !isRef {
			return false
		}
	}
	return true
}

// goInlineStruct unwraps pointers, slices and generic wrappers such as
// nullable.Nullable[T] from a field type and returns the anonymous struct, if
// that is what the field is.
func goInlineStruct(expr ast.Expr) *ast.StructType {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.ArrayType:
			expr = e.Elt
		case *ast.IndexExpr:
			expr = e.Index
		case *ast.ParenExpr:
			expr = e.X
		case *ast.StructType:
			return e
		default:
			return nil
		}
	}
}

func (c *tagChecker) compare(path string, props map[string]any, required map[string]bool, st *ast.StructType, stats *tagStats, recurse bool) {
	tags := map[string]bool{}
	fieldTypes := map[string]ast.Expr{}
	var names []string
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			c.problemf("%s: embedded field %s is not checked; flatten it or extend the test", path, exprString(field.Type))
			continue
		}
		raw := ""
		if field.Tag != nil {
			raw, _ = strconv.Unquote(field.Tag.Value)
		}
		tag, hasTag := reflect.StructTag(raw).Lookup("json")
		if !hasTag {
			if field.Names[0].IsExported() {
				c.problemf("%s: exported field %s has no json tag", path, field.Names[0].Name)
			}
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if _, dup := tags[name]; dup {
			c.problemf("%s: json tag %q appears on more than one field", path, name)
			continue
		}
		tags[name] = slices.Contains(strings.Split(opts, ","), "omitempty")
		fieldTypes[name] = field.Type
		names = append(names, name)
	}
	sort.Strings(names)
	tagList := strings.Join(names, ", ")

	propNames := make([]string, 0, len(props))
	for p := range props {
		propNames = append(propNames, p)
	}
	sort.Strings(propNames)
	for _, p := range propNames {
		omitempty, ok := tags[p]
		if !ok {
			c.problemf("%s.%s: spec property has no json tag (tags: %s)", path, p, tagList)
			continue
		}
		switch {
		case required[p] && omitempty:
			c.problemf("%s.%s: required in the spec but the tag has omitempty", path, p)
		case !required[p] && !omitempty:
			c.problemf("%s.%s: optional in the spec but the tag has no omitempty", path, p)
		}
		if recurse {
			c.compareNested(path+"."+p, props[p], fieldTypes[p], stats)
		}
	}
	for _, name := range names {
		if _, ok := props[name]; !ok {
			c.problemf("%s: json tag %q is not a spec property", path, name)
		}
	}
}

func (c *tagChecker) compareNested(path string, prop any, typ ast.Expr, stats *tagStats) {
	goStruct := goInlineStruct(typ)
	if goStruct == nil {
		if _, ok := c.inlineObject(prop, false); ok {
			c.problemf("%s: spec property is an inline object but the Go field is not an anonymous struct", path)
		}
		return
	}
	inline, ok := c.inlineObject(prop, true)
	if !ok {
		c.problemf("%s: Go field is an anonymous struct but the spec property is not an object with properties", path)
		return
	}
	props, required := c.properties(inline, 0)
	stats.nested++
	c.compare(path, props, required, goStruct, stats, true)
}

func exprString(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return "*" + exprString(e.X)
	case *ast.SelectorExpr:
		return exprString(e.X) + "." + e.Sel.Name
	}
	return fmt.Sprintf("%T", e)
}

// typeRange returns the byte range of the named type declaration in src.
func typeRange(t *testing.T, src string, name string) (int, int) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "types.gen.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
			for _, sp := range gd.Specs {
				if ts := sp.(*ast.TypeSpec); ts.Name.Name == name {
					return fset.Position(ts.Pos()).Offset, fset.Position(ts.End()).Offset
				}
			}
		}
	}
	t.Fatalf("type %s not found in the Go source", name)
	return 0, 0
}

// editInType replaces old with repl once, inside the declaration of the named
// type only. It fails the test unless old occurs there exactly once, so an
// edit that no longer matches cannot let the drift test pass silently.
func editInType(t *testing.T, src, typeName, old, repl string) string {
	t.Helper()
	start, end := typeRange(t, src, typeName)
	body := src[start:end]
	if n := strings.Count(body, old); n != 1 {
		t.Fatalf("%s: expected exactly one %q in the declaration, found %d", typeName, old, n)
	}
	return src[:start] + strings.Replace(body, old, repl, 1) + src[end:]
}

func TestJSONTagsCheckDetectsDrift(t *testing.T) {
	spec, err := os.ReadFile(specFile)
	if err != nil {
		t.Fatal(err)
	}
	goBytes, err := os.ReadFile(typesGoFile)
	if err != nil {
		t.Fatal(err)
	}
	src := string(goBytes)

	if problems, err := jsonTagProblems(spec, goBytes); err != nil || len(problems) != 0 {
		t.Fatalf("the unedited tree must be clean to make the edits below meaningful: %v %v", problems, err)
	}

	for _, tc := range []struct {
		name     string
		typeName string
		old, new string
		want     string
	}{
		{"renamed tag", "GpuType", `json:"pool"`, `json:"poolX"`, "GpuType.pool: spec property has no json tag"},
		{"renamed tag is an extra tag", "GpuType", `json:"pool"`, `json:"poolX"`, `GpuType: json tag "poolX" is not a spec property`},
		{"optional lost omitempty", "CreateTemplateRequest", `json:"disk,omitempty"`, `json:"disk"`, "CreateTemplateRequest.disk: optional in the spec but the tag has no omitempty"},
		{"required gained omitempty", "Pod", `json:"status"`, `json:"status,omitempty"`, "Pod.status: required in the spec but the tag has omitempty"},
		{"nested inline struct", "CreateEndpointRequest", `json:"idleTimeout,omitempty"`, `json:"idleTimeoutX,omitempty"`, "CreateEndpointRequest.workers.idleTimeout: spec property has no json tag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edited := editInType(t, src, tc.typeName, tc.old, tc.new)
			problems, err := jsonTagProblems(spec, []byte(edited))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, tc.want) }) {
				t.Errorf("want a problem containing %q, got %q", tc.want, problems)
			}
		})
	}
}

// A small spec and Go source pair exercising allOf, an inline nested object,
// an optional and a required property, and a type alias, independent of the
// real files.
const miniSpec = `
openapi: 3.1.0
components:
  schemas:
    Base:
      type: object
      required: [id]
      properties:
        id: {type: string}
    Widget:
      allOf:
        - $ref: '#/components/schemas/Base'
        - type: object
          required: [size]
          properties:
            size: {type: integer}
            note: {type: [string, 'null']}
            limits:
              type: object
              required: [max]
              properties:
                max: {type: integer}
                min: {type: integer}
    WidgetAlias:
      $ref: '#/components/schemas/Widget'
`

const miniGo = `package types

type Widget struct {
	Id     string  ` + "`json:\"id\"`" + `
	Limits *struct {
		Max int  ` + "`json:\"max\"`" + `
		Min *int ` + "`json:\"min,omitempty\"`" + `
	} ` + "`json:\"limits,omitempty\"`" + `
	Note *string ` + "`json:\"note,omitempty\"`" + `
	Size int     ` + "`json:\"size\"`" + `
}

type Base struct {
	Id string ` + "`json:\"id\"`" + `
}

type WidgetAlias = Widget
`

func TestJSONTagsCheckOnMinimalExample(t *testing.T) {
	problems, err := jsonTagProblems([]byte(miniSpec), []byte(miniGo))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("the matching pair must be clean, got %q", problems)
	}

	for _, tc := range []struct {
		name     string
		old, new string
		want     string
	}{
		{"renamed property", `json:"size"`, `json:"sizeX"`, "Widget.size: spec property has no json tag"},
		{"merged allOf property", "Id     string  `json:\"id\"`", "Id     string  `json:\"idX\"`", "Widget.id: spec property has no json tag"},
		{"optional lost omitempty", `json:"note,omitempty"`, `json:"note"`, "Widget.note: optional in the spec but the tag has no omitempty"},
		{"required gained omitempty", `json:"size"`, `json:"size,omitempty"`, "Widget.size: required in the spec but the tag has omitempty"},
		{"nested required gained omitempty", `json:"max"`, `json:"max,omitempty"`, "Widget.limits.max: required in the spec but the tag has omitempty"},
		{"nested optional lost omitempty", `json:"min,omitempty"`, `json:"min"`, "Widget.limits.min: optional in the spec but the tag has no omitempty"},
		{"nested extra tag", `json:"min,omitempty"`, `json:"min,omitempty"` + "`\n\tExtra int `json:\"extra\"", "Widget.limits: json tag \"extra\" is not a spec property"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if n := strings.Count(miniGo, tc.old); n != 1 {
				t.Fatalf("expected one %q in the example, found %d", tc.old, n)
			}
			edited := strings.Replace(miniGo, tc.old, tc.new, 1)
			problems, err := jsonTagProblems([]byte(miniSpec), []byte(edited))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, tc.want) }) {
				t.Errorf("want a problem containing %q, got %q", tc.want, problems)
			}
		})
	}

	// A spec-side rename against unchanged Go source.
	renamed := strings.Replace(miniSpec, "note: {", "remark: {", 1)
	problems, err = jsonTagProblems([]byte(renamed), []byte(miniGo))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Widget.remark: spec property has no json tag",
		`Widget: json tag "note" is not a spec property`,
	} {
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, want) }) {
			t.Errorf("want a problem containing %q, got %q", want, problems)
		}
	}

	// A schema whose Go type is missing, or is not a struct, is reported.
	noType := strings.Replace(miniGo, "type WidgetAlias = Widget", "type WidgetAlias = string", 1)
	problems, err = jsonTagProblems([]byte(miniSpec), []byte(noType))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(problems, func(p string) bool { return strings.HasPrefix(p, "WidgetAlias: ") }) {
		t.Errorf("want a problem for the non-struct alias, got %q", problems)
	}
}

// containerSpec and containerGo cover shapes the first example does not:
// required declared in a different allOf member than the properties, an array
// of inline objects, and nullable inline objects in both OpenAPI 3.1 spellings.
const containerSpec = `
openapi: 3.1.0
components:
  schemas:
    Holder:
      allOf:
        - type: object
          properties:
            a: {type: string}
            rows:
              type: array
              items:
                type: object
                required: [name]
                properties:
                  name: {type: string}
                  size: {type: integer}
            viaAnyOf:
              anyOf:
                - type: object
                  required: [k]
                  properties:
                    k: {type: integer}
                - type: 'null'
            viaTypeList:
              type: [object, 'null']
              properties:
                v: {type: integer}
        - type: object
          required: [a]
`

const containerGo = `package types

type Holder struct {
	A    string ` + "`json:\"a\"`" + `
	Rows *[]struct {
		Name string ` + "`json:\"name\"`" + `
		Size *int   ` + "`json:\"size,omitempty\"`" + `
	} ` + "`json:\"rows,omitempty\"`" + `
	ViaAnyOf *struct {
		K int ` + "`json:\"k\"`" + `
	} ` + "`json:\"viaAnyOf,omitempty\"`" + `
	ViaTypeList *struct {
		V *int ` + "`json:\"v,omitempty\"`" + `
	} ` + "`json:\"viaTypeList,omitempty\"`" + `
}
`

func TestJSONTagsCheckOnContainerShapes(t *testing.T) {
	problems, err := jsonTagProblems([]byte(containerSpec), []byte(containerGo))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("the matching pair must be clean, got %q", problems)
	}

	for _, tc := range []struct {
		name     string
		old, new string
		want     string
	}{
		{"required in another allOf member", `json:"a"`, `json:"a,omitempty"`, "Holder.a: required in the spec but the tag has omitempty"},
		{"array element rename", `json:"name"`, `json:"nameX"`, "Holder.rows.name: spec property has no json tag (tags: nameX, size)"},
		{"array element omitempty", `json:"size,omitempty"`, `json:"size"`, "Holder.rows.size: optional in the spec but the tag has no omitempty"},
		{"anyOf nullable object rename", `json:"k"`, `json:"kX"`, "Holder.viaAnyOf.k: spec property has no json tag (tags: kX)"},
		{"anyOf nullable object required", `json:"k"`, `json:"k,omitempty"`, "Holder.viaAnyOf.k: required in the spec but the tag has omitempty"},
		{"type list nullable object rename", `json:"v,omitempty"`, `json:"vX,omitempty"`, "Holder.viaTypeList.v: spec property has no json tag (tags: vX)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if n := strings.Count(containerGo, tc.old); n != 1 {
				t.Fatalf("expected one %q in the example, found %d", tc.old, n)
			}
			edited := strings.Replace(containerGo, tc.old, tc.new, 1)
			problems, err := jsonTagProblems([]byte(containerSpec), []byte(edited))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(problems, tc.want) {
				t.Errorf("want the problem %q, got %q", tc.want, problems)
			}
		})
	}
}

func TestJSONTagsCheckErrorPaths(t *testing.T) {
	const spec = `
openapi: 3.1.0
components:
  schemas:
    Thing:
      type: object
      required: [x]
      properties:
        x: {type: string}
    Missing:
      type: object
      properties:
        m: {type: string}
`
	for _, tc := range []struct {
		name  string
		goSrc string
		want  []string
	}{
		{
			name:  "untagged exported field",
			goSrc: "package types\ntype Thing struct {\n\tX string `json:\"x\"`\n\tY string\n}\ntype Missing struct {\n\tM *string `json:\"m,omitempty\"`\n}\n",
			want:  []string{"Thing: exported field Y has no json tag"},
		},
		{
			name:  "duplicate tag",
			goSrc: "package types\ntype Thing struct {\n\tX string `json:\"x\"`\n\tX2 string `json:\"x\"`\n}\ntype Missing struct {\n\tM *string `json:\"m,omitempty\"`\n}\n",
			want:  []string{`Thing: json tag "x" appears on more than one field`},
		},
		{
			name:  "dash tag",
			goSrc: "package types\ntype Thing struct {\n\tX string `json:\"x\"`\n\tZ string `json:\"-\"`\n}\ntype Missing struct {\n\tM *string `json:\"m,omitempty\"`\n}\n",
			want:  []string{`Thing: json tag "-" is not a spec property`},
		},
		{
			name:  "schema with no Go type",
			goSrc: "package types\ntype Thing struct {\n\tX string `json:\"x\"`\n}\n",
			want:  []string{"Missing: schema has properties but there is no Go type of that name"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			problems, err := jsonTagProblems([]byte(spec), []byte(tc.goSrc))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(problems, tc.want) {
				t.Errorf("problems = %q, want %q", problems, tc.want)
			}
		})
	}
}
