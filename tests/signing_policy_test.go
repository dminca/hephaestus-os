package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestVendorSigningPolicy(t *testing.T) {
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
	found := false
	for _, module := range config.Modules {
		if module.Type == "signing" {
			t.Fatal("BlueBuild signing module writes the vendor policy to /etc")
		}
		for _, script := range module.Scripts {
			if script == "install-signing-policy.sh" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("vendor signing policy script must be included in the recipe")
	}

	const base = `{"default":[{"type":"reject"}],"transports":{"docker":{"":[{"type":"reject"}],"ghcr.io/secureblue":[{"type":"sigstoreSigned","keyPath":"/secureblue.pub"}]}}}`
	key := readFile(t, filepath.Join(repository(t), "cosign.pub"))
	for _, scenario := range []struct {
		name  string
		base  string
		key   string
		valid bool
	}{
		{"secure policy", base, key, true},
		{"invalid key", base, "invalid", false},
		{"permissive default", strings.Replace(base, `"type":"reject"`, `"type":"insecureAcceptAnything"`, 1), key, false},
		{"permissive docker fallback", strings.Replace(base, `"":[{"type":"reject"}]`, `"":[{"type":"insecureAcceptAnything"}]`, 1), key, false},
		{"conflicting tag", strings.Replace(base, `"ghcr.io/secureblue":`, `"ghcr.io/dminca/hephaestus-os:latest":[{"type":"reject"}],"ghcr.io/secureblue":`, 1), key, false},
		{"invalid JSON", `{`, key, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			root := t.TempDir()
			policy := filepath.Join(root, "usr/share/containers/policy.json")
			keySource := filepath.Join(root, "etc/pki/containers/hephaestus-os.pub")
			if err := os.MkdirAll(filepath.Dir(policy), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(keySource), 0o755); err != nil {
				t.Fatal(err)
			}
			writeFile(t, policy, scenario.base, 0o644)
			writeFile(t, keySource, scenario.key, 0o644)
			command := exec.Command("bash", filepath.Join(repository(t), "files/scripts/install-signing-policy.sh"), root)
			command.Env = append(os.Environ(), "IMAGE_REGISTRY=ghcr.io/dminca", "IMAGE_NAME=hephaestus-os")
			output, err := command.CombinedOutput()
			if (err == nil) != scenario.valid {
				t.Fatalf("success=%v, want %v: %s", err == nil, scenario.valid, output)
			}
			if !scenario.valid {
				if got := readFile(t, policy); got != scenario.base {
					t.Fatal("failed build changed vendor policy")
				}
				return
			}

			var got, expected map[string]any
			if err := json.Unmarshal([]byte(readFile(t, policy)), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(base), &expected); err != nil {
				t.Fatal(err)
			}
			docker := expected["transports"].(map[string]any)["docker"].(map[string]any)
			docker["ghcr.io/dminca/hephaestus-os"] = []any{map[string]any{
				"type": "sigstoreSigned", "keyPath": "/usr/share/pki/containers/hephaestus-os.pub",
				"signedIdentity": map[string]any{"type": "matchRepository"},
			}}
			if !reflect.DeepEqual(got, expected) {
				t.Fatalf("vendor policy differs: got %#v, want %#v", got, expected)
			}
			if gotKey := readFile(t, filepath.Join(root, "usr/share/pki/containers/hephaestus-os.pub")); gotKey != key {
				t.Fatal("vendor public key differs from build key")
			}
			registry := filepath.Join(root, "usr/share/containers/registries.d/dminca-hephaestus-os.yaml")
			if gotConfig := readFile(t, registry); gotConfig != "docker:\n  ghcr.io/dminca/hephaestus-os:\n    use-sigstore-attachments: true\n" {
				t.Fatalf("unexpected registry configuration: %s", gotConfig)
			}
			if _, err := os.Stat(filepath.Join(root, "etc/containers/policy.json")); !os.IsNotExist(err) {
				t.Fatalf("vendor setup must not create /etc/containers/policy.json: %v", err)
			}
		})
	}
}
