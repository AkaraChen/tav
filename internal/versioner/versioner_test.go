package versioner

import (
	"strings"
	"testing"

	"github.com/akarachen/tav/internal/testutil/tempfile"
)

func TestBumpProjectStandardLayout(t *testing.T) {
	t.Parallel()

	project := tempfile.New(t)
	project.Write(t, "package.json", "{\n  \"name\": \"demo\",\n  \"version\": \"1.2.3\",\n  \"private\": true\n}\n")
	project.Write(t, "src-tauri/Cargo.toml", "[package]\nname = \"demo\"\nversion = \"1.2.3\" # keep comment\nedition = \"2021\"\n\n[dependencies]\ntauri = { version = \"2\", features = [] }\n")
	project.Write(t, "src-tauri/tauri.conf.json", "{\n  \"$schema\": \"https://schema.tauri.app/config/2\",\n  \"productName\": \"demo\",\n  \"version\": \"1.2.3\"\n}\n")

	paths, err := ResolvePaths(project.Root, "", "", "")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	result, err := BumpProject(paths, "patch")
	if err != nil {
		t.Fatalf("BumpProject() error = %v", err)
	}

	if result.OldVersion != "1.2.3" || result.NewVersion != "1.2.4" {
		t.Fatalf("unexpected result versions: %#v", result)
	}

	packageJSON := project.Read(t, "package.json")
	if !strings.Contains(packageJSON, "\"version\": \"1.2.4\"") {
		t.Fatalf("package.json version not updated: %s", packageJSON)
	}

	cargo := project.Read(t, "src-tauri/Cargo.toml")
	if !strings.Contains(cargo, "version = \"1.2.4\" # keep comment") {
		t.Fatalf("Cargo.toml version not updated in place: %s", cargo)
	}
	if !strings.Contains(cargo, "tauri = { version = \"2\", features = [] }") {
		t.Fatalf("dependency version should not change: %s", cargo)
	}

	tauri := project.Read(t, "src-tauri/tauri.conf.json")
	if !strings.Contains(tauri, "\"version\": \"1.2.4\"") {
		t.Fatalf("tauri.conf.json version not updated: %s", tauri)
	}
}

func TestBumpProjectSkipsMissingVersionFields(t *testing.T) {
	t.Parallel()

	project := tempfile.New(t)
	project.Write(t, "package.json", "{\n  \"name\": \"demo\"\n}\n")
	project.Write(t, "src-tauri/Cargo.toml", "[package]\nname = \"demo\"\nedition = \"2021\"\n")
	project.Write(t, "src-tauri/tauri.conf.json", "{\n  \"version\": \"0.1.0\"\n}\n")

	paths, err := ResolvePaths(project.Root, "", "", "")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	result, err := BumpProject(paths, "minor")
	if err != nil {
		t.Fatalf("BumpProject() error = %v", err)
	}

	if result.NewVersion != "0.2.0" {
		t.Fatalf("BumpProject() new version = %s, want 0.2.0", result.NewVersion)
	}

	if len(result.Skipped) != 2 {
		t.Fatalf("expected 2 skipped files, got %#v", result.Skipped)
	}

	if got := project.Read(t, "package.json"); strings.Contains(got, "\"version\"") {
		t.Fatalf("package.json should remain without version: %s", got)
	}

	if got := project.Read(t, "src-tauri/Cargo.toml"); strings.Contains(got, "version =") {
		t.Fatalf("Cargo.toml should remain without version: %s", got)
	}

	if got := project.Read(t, "src-tauri/tauri.conf.json"); !strings.Contains(got, "\"version\": \"0.2.0\"") {
		t.Fatalf("tauri.conf.json version not updated: %s", got)
	}
}

func TestBumpProjectCreatesTauriPackageVersion(t *testing.T) {
	t.Parallel()

	project := tempfile.New(t)
	project.Write(t, "package.json", "{\n  \"name\": \"demo\",\n  \"version\": \"1.0.0\"\n}\n")
	project.Write(t, "src-tauri/tauri.conf.json", "{\n  \"package\": {\n    \"productName\": \"demo\"\n  }\n}\n")

	paths, err := ResolvePaths(project.Root, "", "", "")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	result, err := BumpProject(paths, "beta")
	if err != nil {
		t.Fatalf("BumpProject() error = %v", err)
	}

	if result.NewVersion != "1.0.1-beta.1" {
		t.Fatalf("BumpProject() new version = %s, want 1.0.1-beta.1", result.NewVersion)
	}

	tauri := project.Read(t, "src-tauri/tauri.conf.json")
	if !strings.Contains(tauri, "\"version\": \"1.0.1-beta.1\"") {
		t.Fatalf("tauri.conf.json package.version not created: %s", tauri)
	}
}

func TestBumpProjectFailsOnVersionMismatch(t *testing.T) {
	t.Parallel()

	project := tempfile.New(t)
	project.Write(t, "package.json", "{\n  \"version\": \"1.0.0\"\n}\n")
	project.Write(t, "src-tauri/Cargo.toml", "[package]\nversion = \"1.0.1\"\n")
	project.Write(t, "src-tauri/tauri.conf.json", "{\n  \"version\": \"1.0.0\"\n}\n")

	paths, err := ResolvePaths(project.Root, "", "", "")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	if _, err := BumpProject(paths, "patch"); err == nil {
		t.Fatal("BumpProject() expected a version mismatch error")
	}
}
