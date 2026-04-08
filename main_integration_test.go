package main_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/akarachen/tav/internal/testutil/tempfile"
)

func TestCLIBumpCommand(t *testing.T) {
	project := tempfile.New(t)
	project.Write(t, "package.json", "{\n  \"name\": \"demo\",\n  \"version\": \"1.2.3\"\n}\n")
	project.Write(t, "src-tauri/Cargo.toml", "[package]\nname = \"demo\"\nversion = \"1.2.3\"\nedition = \"2021\"\n")
	project.Write(t, "src-tauri/tauri.conf.json", "{\n  \"productName\": \"demo\",\n  \"version\": \"1.2.3\"\n}\n")

	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}

	runtime := tempfile.New(t)
	goCache := runtime.MkdirAll(t, "gocache")
	goTmp := runtime.MkdirAll(t, "gotmp")

	cmd := exec.Command("go", "run", ".", "alpha", "--dir", project.Root)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"GOCACHE="+goCache,
		"GOTMPDIR="+goTmp,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run failed: %v\n%s", err, output)
	}

	stdout := string(output)
	if !strings.Contains(stdout, "1.2.3") || !strings.Contains(stdout, "1.2.4-alpha.1") {
		t.Fatalf("unexpected cli output: %s", stdout)
	}

	for _, path := range []string{
		project.Path("package.json"),
		project.Path("src-tauri/Cargo.toml"),
		project.Path("src-tauri/tauri.conf.json"),
	} {
		if !strings.Contains(stdout, path) {
			t.Fatalf("cli output missing path %q: %s", path, stdout)
		}
	}

	if got := project.Read(t, "package.json"); !strings.Contains(got, "\"version\": \"1.2.4-alpha.1\"") {
		t.Fatalf("package.json version not updated: %s", got)
	}

	if got := project.Read(t, "src-tauri/Cargo.toml"); !strings.Contains(got, "version = \"1.2.4-alpha.1\"") {
		t.Fatalf("Cargo.toml version not updated: %s", got)
	}

	if got := project.Read(t, "src-tauri/tauri.conf.json"); !strings.Contains(got, "\"version\": \"1.2.4-alpha.1\"") {
		t.Fatalf("tauri.conf.json version not updated: %s", got)
	}
}
