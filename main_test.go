package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vetro/internal/domain/vetro"
)

func TestStagingGIRs(t *testing.T) {
	dir := t.TempDir()
	staging := filepath.Join(dir, "share", "gir-1.0")
	host := filepath.Join(dir, "host")
	tools := filepath.Join(dir, "bin")
	for _, path := range []string{staging, host, tools} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, contents string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(staging, "Sit-1.gir"),
		`<repository><namespace name="Sit"><class name="Widget"/><class name="Stack"/><class name="Box"/></namespace></repository>`, 0644)
	write(filepath.Join(staging, "Singularity-1.gir"),
		`<repository><namespace name="Singularity"><class name="WidgetsAppSidebar"/><class name="WidgetsWindow"/></namespace></repository>`, 0644)
	write(filepath.Join(host, "Gtk-4.gir"),
		`<repository><namespace name="Gtk"><class name="Widget"/><class name="Stack"/><class name="HostOnly"/></namespace></repository>`, 0644)
	write(filepath.Join(tools, "pkg-config"), "#!/bin/sh\nprintf '%s\\n' \"$TEST_HOST_GIR_DIR\"\n", 0755)
	in, out := filepath.Join(dir, "store.vetro"), filepath.Join(dir, "store.ui")
	write(in, `Template(class: "StoreWindow", parent: "Window") {
    VBox {
        AppSidebar(id: "sidebar")
        Stack(id: "main_stack")
    }
}`, 0644)
	t.Setenv("PATH", tools)
	t.Setenv("TEST_HOST_GIR_DIR", host)
	for _, source := range []string{"flag", "environment", "xdg"} {
		t.Run(source, func(t *testing.T) {
			saved := vetro.MetadataManager
			t.Cleanup(func() { vetro.MetadataManager = saved })
			t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "cache"))
			t.Setenv("VETRO_GIR_PATH", "")
			cli := &VetroCLI{In: in, Out: out}
			switch source {
			case "flag":
				cli.GirPath = staging
			case "environment":
				t.Setenv("VETRO_GIR_PATH", staging)
			case "xdg":
				t.Setenv("XDG_DATA_HOME", filepath.Dir(staging))
			}
			if err := cli.Run(); err != nil {
				t.Fatal(err)
			}
			if _, ok := vetro.MetadataManager.Metadata.Classes["GtkHostOnly"]; ok {
				t.Fatal("loaded the build host GIR")
			}
			ui, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			for _, expected := range []string{`parent="SingularityWidgetsWindow"`, `class="SitBox"`, `class="SitStack"`, `class="SingularityWidgetsAppSidebar"`} {
				if !strings.Contains(string(ui), expected) {
					t.Errorf("missing %s in\n%s", expected, ui)
				}
			}
		})
	}
}
