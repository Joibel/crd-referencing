// overrides counts the fields set beside each $ref.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"
)

func main() {
	combos, total := map[string]int{}, 0
	var visit func(any)
	visit = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if ref, ok := v["$ref"].(string); ok && strings.HasPrefix(ref, "#/definitions/") {
				var keys []string
				for k := range v {
					if k != "$ref" {
						keys = append(keys, k)
					}
				}
				sort.Strings(keys)
				combos[strings.Join(keys, "+")]++
				total++
			}
			for _, c := range v {
				visit(c)
			}
		case []any:
			for _, c := range v {
				visit(c)
			}
		}
	}
	for _, f := range os.Args[1:] {
		raw, err := os.ReadFile(f)
		if err != nil {
			panic(err)
		}
		var obj any
		if err := yaml.Unmarshal(raw, &obj); err != nil {
			panic(err)
		}
		visit(obj)
	}
	fmt.Println("total", total)
	for k, n := range combos {
		fmt.Printf("%d\t%q\n", n, k)
	}
}
