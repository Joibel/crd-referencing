/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package crd

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	apiextensionsv1 "k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"sigs.k8s.io/controller-tools/pkg/loader"
)

// PROTOTYPE: local $ref support for CRD schemas.
//
// A reference is a schema node of the form
//
//	{"$ref": "#/definitions/<name>", <overrides>}
//
// where <name> is a key of "definitions" at the root of the same
// openAPIV3Schema. It means: take the definition, and replace each top-level
// field that is also set beside the $ref. Structural fields (see
// notOverridable) cannot be set beside a $ref.
//
// References are only emitted where expanding them gives back exactly the
// schema that would have been generated without them.

// notOverridable are the JSONSchemaProps fields which may not appear beside a $ref.
var notOverridable = map[string]bool{
	"ID": true, "Schema": true, "Ref": true, "Type": true, "Definitions": true,
	"Properties": true, "PatternProperties": true, "Dependencies": true,
	"AdditionalProperties": true, "Items": true, "AdditionalItems": true,
	"AllOf": true, "AnyOf": true, "OneOf": true, "Not": true,
}

// schemaHint is an unflattened schema that a flattened node may have come from.
type schemaHint struct {
	schema *apiextensionsv1.JSONSchemaProps
	pkg    *loader.Package
}

type localRefs struct {
	parser     *Parser
	maxDescLen *int
	full       map[TypeIdent]*apiextensionsv1.JSONSchemaProps
	idents     map[string]TypeIdent
	defs       map[string]*apiextensionsv1.JSONSchemaProps
}

// useLocalRefs rewrites the flattened schema of the given root type in place,
// moving repeated types into definitions.
func (p *Parser) useLocalRefs(root TypeIdent, schema *apiextensionsv1.JSONSchemaProps, maxDescLen *int) error {
	original := schema.DeepCopy()
	l := &localRefs{
		parser:     p,
		maxDescLen: maxDescLen,
		full:       map[TypeIdent]*apiextensionsv1.JSONSchemaProps{},
		idents:     map[string]TypeIdent{},
		defs:       map[string]*apiextensionsv1.JSONSchemaProps{},
	}
	l.children(schema, l.rootHints(root))
	if err := l.inlineUnprofitable(schema); err != nil {
		return err
	}
	if len(l.defs) > 0 {
		schema.Definitions = apiextensionsv1.JSONSchemaDefinitions{}
		for name, def := range l.defs {
			schema.Definitions[name] = *def
		}
	}

	expanded, err := ExpandLocalRefs(schema)
	if err != nil {
		return err
	}
	if !equality.Semantic.DeepEqual(original, expanded) {
		return fmt.Errorf("schema for %s does not survive a round trip through local references", root)
	}
	return nil
}

// useLocalRefsInCRD applies useLocalRefs to each version of the CRD.
func (p *Parser) useLocalRefsInCRD(groupKind schema.GroupKind, crd *apiextensionsv1.CustomResourceDefinition, maxDescLen *int) error {
	for pkg, gv := range p.GroupVersions {
		typ := TypeIdent{Package: pkg, Name: groupKind.Kind}
		if gv.Group != groupKind.Group || p.Types[typ] == nil {
			continue
		}
		for i := range crd.Spec.Versions {
			ver := &crd.Spec.Versions[i]
			if ver.Name != gv.Version || ver.Schema == nil || ver.Schema.OpenAPIV3Schema == nil || len(ver.Schema.OpenAPIV3Schema.Definitions) > 0 {
				continue
			}
			if err := p.useLocalRefs(typ, ver.Schema.OpenAPIV3Schema, maxDescLen); err != nil {
				return fmt.Errorf("%s %s: %w", groupKind, ver.Name, err)
			}
		}
	}
	return nil
}

func (l *localRefs) rootHints(typ TypeIdent) []schemaHint {
	l.parser.NeedSchemaFor(typ)
	schema := l.parser.Schemata[typ]
	hints, _ := l.resolve([]schemaHint{{schema: &schema, pkg: typ.Package}})
	return hints
}

// resolve follows references and allOf branches, returning every unflattened
// schema that contributes to a node, and the types it references on the way.
func (l *localRefs) resolve(hints []schemaHint) ([]schemaHint, []TypeIdent) {
	var out []schemaHint
	var types []TypeIdent
	seen := map[TypeIdent]bool{}
	for len(hints) > 0 {
		hint := hints[0]
		hints = hints[1:]
		out = append(out, hint)
		if hint.schema.Ref != nil && *hint.schema.Ref != "" {
			ident, err := l.parser.flattener.LookupReference(*hint.schema.Ref, hint.pkg)
			if err == nil && ident.Package != nil && !seen[ident] {
				if schema, found := l.parser.Schemata[ident]; found {
					seen[ident] = true
					types = append(types, ident)
					hints = append(hints, schemaHint{schema: &schema, pkg: ident.Package})
				}
			}
		}
		for i := range hint.schema.AllOf {
			hints = append(hints, schemaHint{schema: &hint.schema.AllOf[i], pkg: hint.pkg})
		}
	}
	return out, types
}

// node replaces the schema with a reference if it can, and otherwise looks for
// references among its children.
func (l *localRefs) node(schema *apiextensionsv1.JSONSchemaProps, hints []schemaHint) {
	hints, types := l.resolve(hints)
	for _, typ := range types {
		if ref := l.reference(schema, typ); ref != nil {
			*schema = *ref
			return
		}
	}
	l.children(schema, hints)
}

func (l *localRefs) children(schema *apiextensionsv1.JSONSchemaProps, hints []schemaHint) {
	for name, prop := range schema.Properties {
		var sub []schemaHint
		for _, hint := range hints {
			if from, ok := hint.schema.Properties[name]; ok {
				sub = append(sub, schemaHint{schema: &from, pkg: hint.pkg})
			}
		}
		l.node(&prop, sub)
		schema.Properties[name] = prop
	}
	if schema.Items != nil && schema.Items.Schema != nil {
		var sub []schemaHint
		for _, hint := range hints {
			if hint.schema.Items != nil && hint.schema.Items.Schema != nil {
				sub = append(sub, schemaHint{schema: hint.schema.Items.Schema, pkg: hint.pkg})
			}
		}
		l.node(schema.Items.Schema, sub)
	}
	if schema.AdditionalProperties != nil && schema.AdditionalProperties.Schema != nil {
		var sub []schemaHint
		for _, hint := range hints {
			if hint.schema.AdditionalProperties != nil && hint.schema.AdditionalProperties.Schema != nil {
				sub = append(sub, schemaHint{schema: hint.schema.AdditionalProperties.Schema, pkg: hint.pkg})
			}
		}
		l.node(schema.AdditionalProperties.Schema, sub)
	}
}

// reference returns a reference to typ that expands to schema, or nil if there isn't one.
func (l *localRefs) reference(schema *apiextensionsv1.JSONSchemaProps, typ TypeIdent) *apiextensionsv1.JSONSchemaProps {
	name := definitionName(typ)
	if known, ok := l.idents[name]; ok && known != typ {
		return nil
	}
	def, ok := l.full[typ]
	if !ok {
		l.parser.NeedFlattenedSchemaFor(typ)
		flattened, found := l.parser.FlattenedSchemata[typ]
		if !found {
			return nil
		}
		def = flattened.DeepCopy()
		if l.maxDescLen != nil {
			TruncateDescription(def, *l.maxDescLen)
		}
		l.full[typ] = def
	}

	ref := &apiextensionsv1.JSONSchemaProps{}
	schemaVal, defVal, refVal := reflect.ValueOf(schema).Elem(), reflect.ValueOf(def).Elem(), reflect.ValueOf(ref).Elem()
	for i := range schemaVal.NumField() {
		if equality.Semantic.DeepEqual(schemaVal.Field(i).Interface(), defVal.Field(i).Interface()) {
			continue
		}
		if notOverridable[schemaVal.Type().Field(i).Name] || isEmptyValue(schemaVal.Field(i)) {
			return nil
		}
		refVal.Field(i).Set(schemaVal.Field(i))
	}
	link := defPrefix + name
	ref.Ref = &link

	// A flattened schema is finite, so it can't contain a node equal to
	// itself. That means this can't recurse into the same type.
	if _, ok := l.defs[name]; !ok {
		l.idents[name] = typ
		compact := def.DeepCopy()
		l.children(compact, l.rootHints(typ))
		l.defs[name] = compact
	}
	return ref
}

// inlineUnprofitable removes definitions that would not make the schema smaller.
func (l *localRefs) inlineUnprofitable(root *apiextensionsv1.JSONSchemaProps) error {
	for {
		// saved is how much smaller the references to a definition are than
		// the schemas they stand for, as stored (protobuf). An override, such as
		// a field's own description, replaces part of the definition, so that
		// part of the definition saves nothing there.
		saved := map[string]int{}
		measure := func(s *apiextensionsv1.JSONSchemaProps) {
			if s.Ref == nil {
				return
			}
			name := strings.TrimPrefix(*s.Ref, defPrefix)
			inlined := s.DeepCopy()
			overlay(inlined, l.defs[name])
			saved[name] += inlined.Size() - s.Size()
		}
		eachSchema(root, measure)
		for _, def := range l.defs {
			eachSchema(def, measure)
		}

		victim := ""
		for _, name := range slices.Sorted(maps.Keys(l.defs)) {
			entry := apiextensionsv1.JSONSchemaProps{
				Definitions: apiextensionsv1.JSONSchemaDefinitions{name: *l.defs[name]},
			}
			empty := apiextensionsv1.JSONSchemaProps{}
			if saved[name] <= entry.Size()-empty.Size() {
				victim = name
				break
			}
		}
		if victim == "" {
			return nil
		}
		def := l.defs[victim]
		delete(l.defs, victim)
		inline := func(s *apiextensionsv1.JSONSchemaProps) {
			if s.Ref != nil && *s.Ref == defPrefix+victim {
				overlay(s, def)
			}
		}
		eachSchema(root, inline)
		for _, other := range l.defs {
			eachSchema(other, inline)
		}
	}
}

// overlay replaces the reference with the definition plus the reference's overrides.
func overlay(ref, def *apiextensionsv1.JSONSchemaProps) {
	out := def.DeepCopy()
	refVal, outVal := reflect.ValueOf(ref).Elem(), reflect.ValueOf(out).Elem()
	for i := range refVal.NumField() {
		if refVal.Type().Field(i).Name != "Ref" && !isEmptyValue(refVal.Field(i)) {
			outVal.Field(i).Set(refVal.Field(i))
		}
	}
	*ref = *out
}

// ExpandLocalRefs returns a copy of a root schema with every local reference
// expanded and the definitions removed. Cycles are an error.
func ExpandLocalRefs(root *apiextensionsv1.JSONSchemaProps) (*apiextensionsv1.JSONSchemaProps, error) {
	out := root.DeepCopy()
	defs := out.Definitions
	out.Definitions = nil

	const inProgress, done = 1, 2
	state := map[string]int{}
	var firstErr error
	var expand func(s *apiextensionsv1.JSONSchemaProps)
	expand = func(s *apiextensionsv1.JSONSchemaProps) {
		if s.Ref == nil || firstErr != nil {
			return
		}
		name := strings.TrimPrefix(*s.Ref, defPrefix)
		def, ok := defs[name]
		switch {
		case !ok:
			firstErr = fmt.Errorf("unresolved reference %q", *s.Ref)
			return
		case state[name] == inProgress:
			firstErr = fmt.Errorf("reference cycle through %q", *s.Ref)
			return
		case state[name] != done:
			state[name] = inProgress
			if def.Ref != nil {
				expand(&def)
			}
			eachSchema(&def, expand)
			defs[name] = def
			state[name] = done
		}
		overlay(s, &def)
	}
	eachSchema(out, expand)
	return out, firstErr
}

// eachSchema calls fn for the schema and everything below it, children first.
func eachSchema(schema *apiextensionsv1.JSONSchemaProps, fn func(*apiextensionsv1.JSONSchemaProps)) {
	inMap := func(m map[string]apiextensionsv1.JSONSchemaProps) {
		for _, name := range slices.Sorted(maps.Keys(m)) {
			s := m[name]
			eachSchema(&s, fn)
			m[name] = s
		}
	}
	inSlice := func(list []apiextensionsv1.JSONSchemaProps) {
		for i := range list {
			eachSchema(&list[i], fn)
		}
	}
	inMap(schema.Properties)
	inMap(schema.PatternProperties)
	if schema.Items != nil {
		if schema.Items.Schema != nil {
			eachSchema(schema.Items.Schema, fn)
		}
		inSlice(schema.Items.JSONSchemas)
	}
	if schema.AdditionalProperties != nil && schema.AdditionalProperties.Schema != nil {
		eachSchema(schema.AdditionalProperties.Schema, fn)
	}
	inSlice(schema.AllOf)
	inSlice(schema.AnyOf)
	inSlice(schema.OneOf)
	if schema.Not != nil {
		eachSchema(schema.Not, fn)
	}
	fn(schema)
}

func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Map, reflect.Slice:
		return v.Len() == 0
	default:
		return v.IsZero()
	}
}

// definitionName names a type the way Kubernetes names its published OpenAPI
// definitions: k8s.io/api/core/v1.Container is io.k8s.api.core.v1.Container.
func definitionName(typ TypeIdent) string {
	parts := strings.Split(loader.NonVendorPath(typ.Package.PkgPath), "/")
	host := strings.Split(parts[0], ".")
	slices.Reverse(host)
	parts[0] = strings.Join(host, ".")
	return strings.Join(parts, ".") + "." + typ.Name
}
