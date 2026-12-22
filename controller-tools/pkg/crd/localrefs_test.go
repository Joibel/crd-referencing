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
	"strings"
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
)

func refTo(name string) apiextensionsv1.JSONSchemaProps {
	link := defPrefix + name
	return apiextensionsv1.JSONSchemaProps{Ref: &link}
}

func TestExpandLocalRefs(t *testing.T) {
	described := refTo("Outer")
	described.Description = "field"
	root := &apiextensionsv1.JSONSchemaProps{
		Properties: map[string]apiextensionsv1.JSONSchemaProps{"a": described, "b": refTo("Outer")},
		Definitions: apiextensionsv1.JSONSchemaDefinitions{
			"Outer": {Description: "type", Properties: map[string]apiextensionsv1.JSONSchemaProps{"inner": refTo("Inner")}},
			"Inner": {Type: "string"},
		},
	}
	got, err := ExpandLocalRefs(root)
	if err != nil {
		t.Fatal(err)
	}
	if got.Definitions != nil {
		t.Error("definitions were kept")
	}
	for name, want := range map[string]string{"a": "field", "b": "type"} {
		prop := got.Properties[name]
		if prop.Ref != nil || prop.Description != want || prop.Properties["inner"].Type != "string" {
			t.Errorf("%s expanded to %+v", name, prop)
		}
	}
	if root.Properties["b"].Ref == nil {
		t.Error("the input was changed")
	}
}

func TestExpandLocalRefsErrors(t *testing.T) {
	for want, defs := range map[string]apiextensionsv1.JSONSchemaDefinitions{
		"cycle": {
			"A": {Properties: map[string]apiextensionsv1.JSONSchemaProps{"b": refTo("B")}},
			"B": {Properties: map[string]apiextensionsv1.JSONSchemaProps{"a": refTo("A")}},
		},
		"unresolved": {},
	} {
		root := refTo("A")
		root.Definitions = defs
		if _, err := ExpandLocalRefs(&root); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want a %s error, got %v", want, err)
		}
	}
}
