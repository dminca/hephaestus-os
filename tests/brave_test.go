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

func TestBraveRecipe(t *testing.T) {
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
		if module.Type == "script" && slices.Contains(module.Scripts, "install-brave.sh") {
			scriptIndex = i
		}
	}
	if filesIndex < 0 || scriptIndex <= filesIndex {
		t.Fatal("the system files module must install the repository before the Brave script runs")
	}

	repo := readFile(t, filepath.Join(repository(t), "files/system/etc/yum.repos.d/brave-browser.repo"))
	for _, line := range []string{
		"[brave-browser]",
		"baseurl=https://brave-browser-rpm-release.s3.brave.com/$basearch",
		"enabled=0",
		"gpgcheck=1",
		"gpgkey=https://brave-browser-rpm-release.s3.brave.com/brave-core.asc",
		"includepkgs=brave-browser brave-keyring",
	} {
		if !slices.Contains(strings.Split(repo, "\n"), line) {
			t.Errorf("Brave repository is missing %q", line)
		}
	}
}

func TestBraveInstall(t *testing.T) {
	for _, scenario := range []struct {
		name          string
		dnfFails      bool
		rpmFails      bool
		missingFile   string
		nonExecutable bool
		wantSuccess   bool
	}{
		{name: "installed", wantSuccess: true},
		{name: "installation fails", dnfFails: true},
		{name: "package missing", rpmFails: true},
		{name: "executable missing", missingFile: "brave-browser"},
		{name: "executable is not executable", nonExecutable: true},
		{name: "desktop entry missing", missingFile: "brave-browser.desktop"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			root := t.TempDir()
			log := filepath.Join(root, "calls")
			for _, command := range []string{"dnf5", "rpm"} {
				stub := "#!/bin/bash\nprintf '%s %s\\n' \"" + command + "\" \"$*\" >> \"$CALL_LOG\"\n"
				if (command == "dnf5" && scenario.dnfFails) || (command == "rpm" && scenario.rpmFails) {
					stub += "exit 1\n"
				}
				writeFile(t, filepath.Join(root, command), stub, 0o755)
			}
			for _, file := range []string{"brave-browser", "brave-browser.desktop"} {
				if file != scenario.missingFile {
					mode := os.FileMode(0o644)
					if file == "brave-browser" && !scenario.nonExecutable {
						mode = 0o755
					}
					writeFile(t, filepath.Join(root, file), "", mode)
				}
			}
			script := readFile(t, filepath.Join(repository(t), "files/scripts/install-brave.sh"))
			script = strings.ReplaceAll(script, "/usr/bin/brave-browser", filepath.Join(root, "brave-browser"))
			script = strings.ReplaceAll(script, "/usr/share/applications/brave-browser.desktop", filepath.Join(root, "brave-browser.desktop"))
			command := exec.Command("bash", "-c", script)
			command.Env = append(os.Environ(), "PATH="+root+string(os.PathListSeparator)+os.Getenv("PATH"), "CALL_LOG="+log)
			output, success := runCommand(t, command)
			if success != scenario.wantSuccess {
				t.Fatalf("installation success = %t, want %t: %s", success, scenario.wantSuccess, output)
			}
			calls := readFile(t, log)
			if !strings.Contains(calls, "dnf5 install --assumeyes --best --setopt=install_weak_deps=False --enable-repo=brave-browser brave-browser\n") {
				t.Fatalf("expected scoped Brave installation, got:\n%s", calls)
			}
			if scenario.dnfFails {
				if strings.Contains(calls, "rpm ") {
					t.Fatal("package check ran after installation failed")
				}
				return
			}
			if !strings.Contains(calls, "rpm -q brave-browser\n") {
				t.Fatalf("expected installed package check, got:\n%s", calls)
			}
			if (scenario.missingFile != "" || scenario.nonExecutable) &&
				!strings.Contains(output, "Brave Browser executable or desktop entry is missing") {
				t.Fatalf("missing file diagnostic not reported: %s", output)
			}
		})
	}
}
