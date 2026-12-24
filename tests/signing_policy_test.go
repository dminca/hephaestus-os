package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestSigningPolicyPreservesSecureblueDefaults(t *testing.T) {
	recipe := readFile(t, filepath.Join(repository(t), "recipes/recipe.yml"))
	var config struct {
		Modules []struct {
			Type    string   `yaml:"type"`
			Scripts []string `yaml:"scripts"`
		} `yaml:"modules"`
	}
	if err := yaml.Unmarshal([]byte(recipe), &config); err != nil {
		t.Fatal(err)
	}
	prepared := false
	signed := false
	for _, module := range config.Modules {
		if module.Type == "script" {
			for _, script := range module.Scripts {
				if script == "install-signing-policy.sh" {
					prepared = true
				}
			}
		}
		if module.Type == "signing" {
			if !prepared {
				t.Fatal("Secureblue policy must be installed before the signing module")
			}
			signed = true
		}
	}
	if !signed {
		t.Fatal("signing module is missing")
	}

	const policy = `{"default":[{"type":"reject"}],"transports":{"docker":{"":[{"type":"reject"}],"ghcr.io/secureblue":[{"type":"sigstoreSigned","keyPath":"/secureblue.pub"}]}}}`
	for _, scenario := range []struct {
		name   string
		source string
		ok     bool
	}{
		{"secure policy", policy, true},
		{"permissive default", strings.Replace(policy, `"type":"reject"`, `"type":"insecureAcceptAnything"`, 1), false},
		{"permissive docker fallback", strings.Replace(policy, `"":[{"type":"reject"}]`, `"":[{"type":"insecureAcceptAnything"}]`, 1), false},
		{"existing image rule", strings.Replace(policy, `"ghcr.io/secureblue"`, `"ghcr.io/dminca/hephaestus-os"`, 1), false},
		{"invalid JSON", `{`, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			directory := t.TempDir()
			source := filepath.Join(directory, "source.json")
			destination := filepath.Join(directory, "destination.json")
			writeFile(t, source, scenario.source, 0o644)
			writeFile(t, destination, "unchanged", 0o644)
			command := exec.Command("bash", filepath.Join(repository(t), "files/scripts/install-signing-policy.sh"), source, destination)
			command.Env = append(os.Environ(), "IMAGE_REGISTRY=ghcr.io/dminca", "IMAGE_NAME=hephaestus-os")
			output, err := command.CombinedOutput()
			if (err == nil) != scenario.ok {
				t.Fatalf("success=%v, want %v: %s", err == nil, scenario.ok, output)
			}
			got := readFile(t, destination)
			want := "unchanged"
			if scenario.ok {
				want = policy
			}
			if got != want {
				t.Fatalf("destination policy = %q, want %q", got, want)
			}
		})
	}
}
