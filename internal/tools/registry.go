package tools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Sabique-Islam/void/internal/assets"
	"gopkg.in/yaml.v3"
)

type Tool struct {
	ID          string            `yaml:"id"`
	Name        string            `yaml:"name"`
	Category    string            `yaml:"category"`
	Description string            `yaml:"description"`
	Check       string            `yaml:"check"`
	Install     map[string]string `yaml:"install"`
}

type Registry struct {
	Tools []Tool `yaml:"tools"`
}

func Load() (*Registry, error) {
	data, err := loadYAML()
	if err != nil {
		return nil, err
	}
	var reg Registry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("parse tools.yaml: %w", err)
	}
	return &reg, nil
}

func loadYAML() ([]byte, error) {
	if data, err := assets.FS.ReadFile("tools.yaml"); err == nil {
		return data, nil
	}
	paths := []string{"data/tools.yaml"}
	dir, _ := os.Getwd()
	for {
		paths = append(paths, filepath.Join(dir, "data/tools.yaml"))
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			return data, nil
		}
	}
	return nil, fmt.Errorf("tools.yaml not found")
}

type CheckResult struct {
	Tool      Tool
	Installed bool
	Version   string
}

func (r *Registry) CheckAll() []CheckResult {
	return r.CheckAllWithProgress(nil)
}

// CheckAllWithProgress runs each tool check, calling onProgress before each (1-indexed index).
func (r *Registry) CheckAllWithProgress(onProgress func(tool Tool, index, total int)) []CheckResult {
	total := len(r.Tools)
	results := make([]CheckResult, 0, total)
	for i, t := range r.Tools {
		if onProgress != nil {
			onProgress(t, i+1, total)
		}
		results = append(results, r.CheckOne(t))
	}
	return results
}

func (r *Registry) CheckOne(t Tool) CheckResult {
	result := CheckResult{Tool: t}
	parts := strings.Fields(t.Check)
	if len(parts) == 0 {
		result.Installed = false
		return result
	}
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		result.Installed = false
		return result
	}
	result.Installed = true
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 {
		result.Version = lines[0]
		if len(result.Version) > 60 {
			result.Version = result.Version[:57] + "..."
		}
	}
	return result
}

func (r *Registry) ByCategory(cat string) []Tool {
	var out []Tool
	for _, t := range r.Tools {
		if t.Category == cat {
			out = append(out, t)
		}
	}
	return out
}

func (r *Registry) ByID(id string) *Tool {
	for i := range r.Tools {
		if r.Tools[i].ID == id {
			return &r.Tools[i]
		}
	}
	return nil
}

func (r *Registry) Categories() []string {
	seen := map[string]bool{}
	var cats []string
	for _, t := range r.Tools {
		if !seen[t.Category] {
			seen[t.Category] = true
			cats = append(cats, t.Category)
		}
	}
	return cats
}

func OSType() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "linux":
		if _, err := os.Stat("/etc/arch-release"); err == nil {
			return "arch"
		}
		if data, err := os.ReadFile("/etc/os-release"); err == nil {
			s := string(data)
			if strings.Contains(s, "Fedora") {
				return "fedora"
			}
		}
		return "debian"
	default:
		return runtime.GOOS
	}
}
