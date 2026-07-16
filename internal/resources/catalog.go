package resources

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Sabique-Islam/void/internal/assets"
	"gopkg.in/yaml.v3"
)

type Category struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Emoji       string `yaml:"emoji"`
	Description string `yaml:"description"`
}

type Resource struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Category    string `yaml:"category"`
	URL         string `yaml:"url"`
	Starred     bool   `yaml:"starred"`
	Type        string `yaml:"type"`
	Description string `yaml:"description"`
	CLITool     string `yaml:"cli_tool"`
}

type Catalog struct {
	Categories []Category `yaml:"categories"`
	Resources  []Resource `yaml:"resources"`
}

func Load() (*Catalog, error) {
	data, err := loadYAML()
	if err != nil {
		return nil, err
	}
	var cat Catalog
	if err := yaml.Unmarshal(data, &cat); err != nil {
		return nil, fmt.Errorf("parse resources.yaml: %w", err)
	}
	return &cat, nil
}

func loadYAML() ([]byte, error) {
	if data, err := assets.FS.ReadFile("resources.yaml"); err == nil {
		return data, nil
	}
	paths := []string{
		"data/resources.yaml",
		filepath.Join(findModuleRoot(), "data/resources.yaml"),
	}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			return data, nil
		}
	}
	return nil, fmt.Errorf("resources.yaml not found")
}

func findModuleRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

func (c *Catalog) CategoryByID(id string) *Category {
	for i := range c.Categories {
		if c.Categories[i].ID == id {
			return &c.Categories[i]
		}
	}
	return nil
}

func (c *Catalog) ByCategory(catID string) []Resource {
	var out []Resource
	for _, r := range c.Resources {
		if r.Category == catID {
			out = append(out, r)
		}
	}
	return out
}

func (c *Catalog) Starred() []Resource {
	var out []Resource
	for _, r := range c.Resources {
		if r.Starred {
			out = append(out, r)
		}
	}
	return out
}

func (c *Catalog) Search(query string) []Resource {
	q := strings.ToLower(query)
	var out []Resource
	for _, r := range c.Resources {
		if strings.Contains(strings.ToLower(r.Name), q) ||
			strings.Contains(strings.ToLower(r.Description), q) ||
			strings.Contains(strings.ToLower(r.Category), q) ||
			strings.Contains(strings.ToLower(r.Type), q) ||
			strings.Contains(strings.ToLower(r.ID), q) {
			out = append(out, r)
		}
	}
	return out
}

func (c *Catalog) ByID(id string) *Resource {
	for i := range c.Resources {
		if c.Resources[i].ID == id {
			return &c.Resources[i]
		}
	}
	return nil
}
