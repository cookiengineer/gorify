package main

import "encoding/json"
import "os"
import "os/exec"
import "path/filepath"
import "strings"
import "testing"

func writeFixture(t *testing.T, files map[string]string) string {

	t.Helper()

	root := t.TempDir()

	for name, content := range files {

		full := filepath.Join(root, name)

		err0 := os.MkdirAll(filepath.Dir(full), 0755)

		if err0 != nil {
			t.Fatalf("Cannot create folder for %s: %v", name, err0)
		}

		err1 := os.WriteFile(full, []byte(content), 0644)

		if err1 != nil {
			t.Fatalf("Cannot write %s: %v", name, err1)
		}

	}

	return root

}

func runGorify(t *testing.T, arguments ...string) (string, int) {

	t.Helper()

	binary := filepath.Join(t.TempDir(), "gorify")
	build := exec.Command("go", "build", "-o", binary, ".")
	build_output, build_err := build.CombinedOutput()

	if build_err != nil {
		t.Fatalf("Cannot build gorify: %v: %s", build_err, build_output)
	}

	command := exec.Command(binary, arguments...)
	output, err := command.CombinedOutput()

	if err == nil {
		return string(output), 0
	} else if exit_error, ok := err.(*exec.ExitError); ok == true {
		return string(output), exit_error.ExitCode()
	} else {

		t.Fatalf("Cannot run gorify: %v", err)
		return "", 2

	}

}

func TestCli_List(t *testing.T) {

	output, code := runGorify(t, "-list")

	if code != 0 {
		t.Fatalf("Expected exit code 0, got %d", code)
	}

	if strings.Contains(output, "style/any") == false {
		t.Fatalf("Expected rule list to contain style/any")
	}

}

func TestCli_Clean(t *testing.T) {

	root := writeFixture(t, map[string]string{
		"go.mod":     "module example.com/demo\n\ngo 1.27\n",
		"pkg/Run.go": "package pkg\n\nfunc Run() {}\n",
	})

	output, code := runGorify(t, root)

	if code != 0 {
		t.Fatalf("Expected exit code 0, got %d: %s", code, output)
	}

}

func TestCli_Json(t *testing.T) {

	root := writeFixture(t, map[string]string{
		"go.mod":     "module example.com/demo\n\ngo 1.27\n",
		"pkg/Bad.go": "package pkg\n\nfunc Bad() interface{} {\n\n\treturn nil\n\n}\n",
	})

	output, code := runGorify(t, "-json", root)

	if code != 1 {
		t.Fatalf("Expected exit code 1, got %d: %s", code, output)
	}

	var diagnostics []jsonDiagnostic
	err := json.Unmarshal([]byte(output), &diagnostics)

	if err != nil {
		t.Fatalf("Cannot parse JSON output: %v", err)
	}

	if len(diagnostics) == 0 || diagnostics[0].Rule != "style/any" {
		t.Fatalf("Expected a style/any diagnostic, got %v", diagnostics)
	}

}
