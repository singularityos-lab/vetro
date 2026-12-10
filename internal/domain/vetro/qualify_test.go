package vetro

import (
	"strings"
	"testing"

	"vetro/internal/domain/vetro/metadata"
)

func withClasses(t *testing.T, names ...string) {
	t.Helper()
	saved := MetadataManager
	t.Cleanup(func() { MetadataManager = saved })
	classes := map[string]*metadata.ClassMetadata{}
	for _, n := range names {
		classes[n] = &metadata.ClassMetadata{Name: n[3:], Namespace: "Gtk"}
	}
	MetadataManager = &metadata.Manager{Metadata: &metadata.Metadata{Classes: classes}}
}

func TestQualifyKeepsForeignTypeWithoutItsGIR(t *testing.T) {
	withClasses(t, "GtkWidget", "GtkBox", "GtkWindow")
	cases := map[string]string{
		"Box":                      "GtkBox",
		"GtkBox":                   "GtkBox",
		"SingularityWidgetsWindow": "SingularityWidgetsWindow",
	}
	for in, want := range cases {
		if got := qualifyGtkClassName(in); got != want {
			t.Errorf("qualifyGtkClassName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTemplateParentWithoutItsGIR(t *testing.T) {
	withClasses(t, "GtkWidget", "GtkBox", "GtkWindow")
	tokens, err := NewLexer(`Template(class: "SingularityAppsWriteWindow", parent: "SingularityWidgetsWindow") {
    VBox(id: "root", spacing: 0)
}`).Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	program, err := NewParser(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	out, err := NewGenerator().Generate(program)
	if err != nil {
		t.Fatal(err)
	}
	want := `<template class="SingularityAppsWriteWindow" parent="SingularityWidgetsWindow">`
	if !strings.Contains(out, want) {
		t.Fatalf("missing %s in\n%s", want, out)
	}
}

func TestTemplateParentWithoutAnyGIR(t *testing.T) {
	saved := MetadataManager
	t.Cleanup(func() { MetadataManager = saved })
	MetadataManager = &metadata.Manager{Metadata: &metadata.Metadata{Classes: map[string]*metadata.ClassMetadata{}}}
	cases := map[string]string{
		"SingularityWidgetsWindow": "SingularityWidgetsWindow",
		"GtkBox":                   "GtkBox",
	}
	for in, want := range cases {
		if got := qualifyTemplateParent(in); got != want {
			t.Errorf("qualifyTemplateParent(%q) = %q, want %q", in, got, want)
		}
	}
}
