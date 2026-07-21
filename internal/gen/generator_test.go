package gen

import (
	"strings"
	"testing"
)

func TestNewProjectData(t *testing.T) {
	data, err := newProjectData("My-FastAPI")
	if err != nil {
		t.Fatalf("newProjectData returned an error: %v", err)
	}

	if data.packageName != "my_fastapi" {
		t.Fatalf("packageName = %q, want %q", data.packageName, "my_fastapi")
	}
	if data.displayName != "My Fastapi" {
		t.Fatalf("displayName = %q, want %q", data.displayName, "My Fastapi")
	}
	if len(data.jwtSecret) != 64 {
		t.Fatalf("JWT secret length = %d, want 64", len(data.jwtSecret))
	}
}

func TestNewProjectDataRejectsInvalidNames(t *testing.T) {
	invalidNames := []string{
		"",
		"123app",
		"../app",
		"my app",
		"my.app",
	}

	for _, name := range invalidNames {
		t.Run(name, func(t *testing.T) {
			if _, err := newProjectData(name); err == nil {
				t.Fatalf("newProjectData(%q) returned no error", name)
			}
		})
	}
}

func TestReplaceTemplateValues(t *testing.T) {
	data := projectData{
		packageName: "smoke_app",
		displayName: "Smoke App",
	}

	got := replaceTemplateValues("from linkup.main import app\nLinkUp", data)
	if strings.Contains(got, "linkup") || strings.Contains(got, "LinkUp") {
		t.Fatalf("template markers were not replaced: %q", got)
	}
	if got != "from smoke_app.main import app\nSmoke App" {
		t.Fatalf("unexpected rendered value: %q", got)
	}
}
