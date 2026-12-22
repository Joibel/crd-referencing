// shipped compares generated baselines with the CRDs committed in each
// project's own repository, matching on CRD name.
package main

import (
	"encoding/csv"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	apiextensionsv1 "k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/yaml"
)

var sep = regexp.MustCompile(`(?m)^---.*$`)

func parse(raw string) (*apiextensionsv1.CustomResourceDefinition, int, int) {
	var crd apiextensionsv1.CustomResourceDefinition
	if yaml.Unmarshal([]byte(raw), &crd) != nil || crd.Kind != "CustomResourceDefinition" {
		return nil, 0, 0
	}
	pb, _ := crd.Marshal()
	j, _ := json.Marshal(crd)
	return &crd, len(pb), len(j)
}

// main takes: <checkout> <base dir> <project>
func main() {
	type found struct {
		crd  *apiextensionsv1.CustomResourceDefinition
		pb   int
		path string
	}
	shipped := map[string]found{}
	_ = filepath.WalkDir(os.Args[1], func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if err == nil && (d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".yaml") && !strings.HasSuffix(p, ".yml") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(raw), "kind: CustomResourceDefinition") {
			return nil
		}
		for _, doc := range sep.Split(string(raw), -1) {
			if !strings.Contains(doc, "kind: CustomResourceDefinition") {
				continue
			}
			// keep the largest committed variant
			if crd, pb, _ := parse(doc); crd != nil && pb > shipped[crd.Name].pb {
				rel, _ := filepath.Rel(os.Args[1], p)
				shipped[crd.Name] = found{crd, pb, rel}
			}
		}
		return nil
	})
	w := csv.NewWriter(os.Stdout)
	defer w.Flush()
	files, _ := filepath.Glob(filepath.Join(os.Args[2], "*.yaml"))
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		crd, pb, _ := parse(string(raw))
		if crd == nil {
			continue
		}
		s, ok := shipped[crd.Name]
		if !ok {
			_ = w.Write([]string{os.Args[3], crd.Name, strconv.Itoa(pb), "", "", "not found"})
			continue
		}
		same := len(s.crd.Spec.Versions) == len(crd.Spec.Versions)
		for i := range crd.Spec.Versions {
			same = same && reflect.DeepEqual(crd.Spec.Versions[i].Schema, s.crd.Spec.Versions[i].Schema)
		}
		_ = w.Write([]string{os.Args[3], crd.Name, strconv.Itoa(pb), strconv.Itoa(s.pb), strconv.FormatBool(same), s.path})
	}
}
