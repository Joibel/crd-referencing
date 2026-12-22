// crdsize compares CRDs generated with and without local references.
//
// It has its own reference expander, separate from the one in the
// controller-gen prototype, and uses it to check that expanding the
// references gives back the original schema.
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	apiextensionsv1 "k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/yaml"
)

type sizes struct{ yaml, json, protobuf, nodes, refs, defs int }

func load(path string) (map[string]any, sizes, error) {
	var s sizes
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, s, err
	}
	s.yaml = len(raw)
	var obj map[string]any
	if err := yaml.Unmarshal(raw, &obj); err != nil {
		return nil, s, err
	}
	compact, err := json.Marshal(obj)
	if err != nil {
		return nil, s, err
	}
	s.json = len(compact)
	var crd apiextensionsv1.CustomResourceDefinition
	if err := json.Unmarshal(compact, &crd); err != nil {
		return nil, s, err
	}
	pb, err := crd.Marshal()
	if err != nil {
		return nil, s, err
	}
	s.protobuf = len(pb)
	return obj, s, nil
}

func roots(crd map[string]any) []map[string]any {
	var out []map[string]any
	spec, _ := crd["spec"].(map[string]any)
	versions, _ := spec["versions"].([]any)
	for _, v := range versions {
		schema, _ := v.(map[string]any)["schema"].(map[string]any)
		if root, ok := schema["openAPIV3Schema"].(map[string]any); ok {
			out = append(out, root)
		}
	}
	return out
}

var (
	schemaMaps  = []string{"properties", "patternProperties", "definitions"}
	schemaLists = []string{"allOf", "anyOf", "oneOf"}
	schemas     = []string{"items", "additionalProperties", "not"}
)

// walk rebuilds a schema, applying fn to each node before visiting its children.
func walk(node map[string]any, fn func(map[string]any) map[string]any) map[string]any {
	node = fn(node)
	out := make(map[string]any, len(node))
	for k, v := range node {
		out[k] = v
	}
	for _, k := range schemaMaps {
		if m, ok := node[k].(map[string]any); ok {
			sub := make(map[string]any, len(m))
			for name, s := range m {
				sub[name] = walk(s.(map[string]any), fn)
			}
			out[k] = sub
		}
	}
	for _, k := range schemaLists {
		if l, ok := node[k].([]any); ok {
			sub := make([]any, len(l))
			for i, s := range l {
				sub[i] = walk(s.(map[string]any), fn)
			}
			out[k] = sub
		}
	}
	for _, k := range schemas {
		if s, ok := node[k].(map[string]any); ok {
			out[k] = walk(s, fn)
		}
	}
	return out
}

func expand(root map[string]any, s *sizes) map[string]any {
	defs, _ := root["definitions"].(map[string]any)
	s.defs += len(defs)
	walk(root, func(n map[string]any) map[string]any {
		if _, ok := n["$ref"]; ok {
			s.refs++
		}
		return n
	})
	body := make(map[string]any, len(root))
	for k, v := range root {
		if k != "definitions" {
			body[k] = v
		}
	}
	return walk(body, func(n map[string]any) map[string]any {
		s.nodes++
		for {
			ref, ok := n["$ref"].(string)
			if !ok {
				return n
			}
			def, ok := defs[strings.TrimPrefix(ref, "#/definitions/")].(map[string]any)
			if !ok {
				panic("unresolved " + ref)
			}
			merged := make(map[string]any, len(def)+len(n))
			for k, v := range def {
				merged[k] = v
			}
			for k, v := range n {
				if k != "$ref" {
					merged[k] = v
				}
			}
			n = merged
		}
	})
}

func main() {
	w := csv.NewWriter(os.Stdout)
	defer w.Flush()
	_ = w.Write([]string{"project", "variant", "crd", "versions", "yaml", "yaml_refs", "json", "json_refs", "protobuf", "protobuf_refs", "schema_nodes", "definitions", "refs", "lossless"})
	bad := false
	for _, variant := range []string{"", "-docs"} {
		files, _ := filepath.Glob(filepath.Join(os.Args[1], "*", "base"+variant, "*.yaml"))
		for _, file := range files {
			project := filepath.Base(filepath.Dir(filepath.Dir(file)))
			base, b, err := load(file)
			if err != nil {
				fmt.Fprintln(os.Stderr, file, err)
				continue
			}
			refsFile := filepath.Join(os.Args[1], project, "refs"+variant, filepath.Base(file))
			refs, r, err := load(refsFile)
			if err != nil {
				fmt.Fprintln(os.Stderr, refsFile, err)
				continue
			}
			baseRoots, refRoots := roots(base), roots(refs)
			same := len(baseRoots) == len(refRoots)
			for i := range refRoots {
				same = same && reflect.DeepEqual(expand(baseRoots[i], &b), expand(refRoots[i], &r))
			}
			bad = bad || !same
			name := map[string]string{"": "as-shipped-options", "-docs": "with-descriptions"}[variant]
			row := []string{project, name, strings.TrimSuffix(filepath.Base(file), ".yaml")}
			for _, n := range []int{len(baseRoots), b.yaml, r.yaml, b.json, r.json, b.protobuf, r.protobuf, b.nodes, r.defs, r.refs} {
				row = append(row, strconv.Itoa(n))
			}
			_ = w.Write(append(row, strconv.FormatBool(same)))
		}
	}
	if bad {
		w.Flush()
		os.Exit(1)
	}
}
