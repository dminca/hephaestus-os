package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestBrambleRecipe(t *testing.T) {
	var recipe struct {
		Modules []struct {
			Type    string   `yaml:"type"`
			Scripts []string `yaml:"scripts"`
			Files   []struct {
				Source      string `yaml:"source"`
				Destination string `yaml:"destination"`
			} `yaml:"files"`
		} `yaml:"modules"`
	}
	if err := yaml.Unmarshal([]byte(readFile(t, filepath.Join(repository(t), "recipes/recipe.yml"))), &recipe); err != nil {
		t.Fatal(err)
	}
	filesIndex, scriptIndex := -1, -1
	for i, module := range recipe.Modules {
		if module.Type == "files" {
			for _, file := range module.Files {
				if file.Source == "system" && file.Destination == "/" {
					filesIndex = i
				}
			}
		}
		if module.Type == "script" && slices.Contains(module.Scripts, "install-bramble.sh") {
			scriptIndex = i
		}
	}
	if filesIndex < 0 || scriptIndex <= filesIndex {
		t.Fatal("the system files module must install the repository before the Bramble script runs")
	}

	repo := readFile(t, filepath.Join(repository(t), "files/system/etc/yum.repos.d/bramble.repo"))
	for _, line := range []string{
		"[bramble]",
		"baseurl=https://apt.bramble.sh/rpm",
		"enabled=0",
		"gpgcheck=1",
		"repo_gpgcheck=1",
		"gpgkey=https://apt.bramble.sh/keys.asc",
		"includepkgs=bramble",
	} {
		if !slices.Contains(strings.Split(repo, "\n"), line) {
			t.Errorf("Bramble repository is missing %q", line)
		}
	}
}

func TestBrambleInstall(t *testing.T) {
	for _, scenario := range []struct {
		name        string
		dnfFails    bool
		rpmFails    bool
		missingFile string
		wantSuccess bool
	}{
		{name: "installed", wantSuccess: true},
		{name: "installation fails", dnfFails: true},
		{name: "package missing", rpmFails: true},
		{name: "executable missing", missingFile: "bramble-desktop"},
		{name: "desktop entry missing", missingFile: "Bramble.desktop"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			root := t.TempDir()
			log := filepath.Join(root, "calls")
			for _, command := range []string{"dnf5", "rpm"} {
				stub := "#!/bin/bash\nprintf '%s %s\\n' \"" + command + "\" \"$*\" >> \"$CALL_LOG\"\n"
				if command == "dnf5" && scenario.dnfFails || command == "rpm" && scenario.rpmFails {
					stub += "exit 1\n"
				}
				writeFile(t, filepath.Join(root, command), stub, 0o755)
			}
			for _, file := range []string{"bramble-desktop", "Bramble.desktop"} {
				if file != scenario.missingFile {
					writeFile(t, filepath.Join(root, file), "", 0o755)
				}
			}
			script := readFile(t, filepath.Join(repository(t), "files/scripts/install-bramble.sh"))
			script = strings.ReplaceAll(script, "/usr/bin/bramble-desktop", filepath.Join(root, "bramble-desktop"))
			script = strings.ReplaceAll(script, "/usr/share/applications/Bramble.desktop", filepath.Join(root, "Bramble.desktop"))
			command := exec.Command("bash", "-c", script)
			command.Env = append(os.Environ(), "PATH="+root+string(os.PathListSeparator)+os.Getenv("PATH"), "CALL_LOG="+log)
			output, success := runCommand(t, command)
			if success != scenario.wantSuccess {
				t.Fatalf("installation success = %t, want %t: %s", success, scenario.wantSuccess, output)
			}
			calls := readFile(t, log)
			if !strings.Contains(calls, "dnf5 install --assumeyes --setopt=install_weak_deps=False --enable-repo=bramble bramble\n") {
				t.Fatalf("expected scoped Bramble installation, got:\n%s", calls)
			}
			if scenario.dnfFails {
				if strings.Contains(calls, "rpm ") {
					t.Fatal("package check ran after installation failed")
				}
				return
			}
			if !strings.Contains(calls, "rpm -q bramble\n") {
				t.Fatalf("expected installed package check, got:\n%s", calls)
			}
			if scenario.missingFile != "" && !strings.Contains(output, "Bramble Desktop executable or desktop entry is missing") {
				t.Fatalf("missing file diagnostic not reported: %s", output)
			}
		})
	}
}
