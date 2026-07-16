package resources_test

import (
	"testing"

	"github.com/Sabique-Islam/void/internal/resources"
)

func TestLoadCatalog(t *testing.T) {
	cat, err := resources.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Resources) < 100 {
		t.Errorf("expected 100+ resources, got %d", len(cat.Resources))
	}
	if len(cat.Categories) < 15 {
		t.Errorf("expected 15+ categories, got %d", len(cat.Categories))
	}
}

func TestSearch(t *testing.T) {
	cat, err := resources.Load()
	if err != nil {
		t.Fatal(err)
	}
	results := cat.Search("portswigger")
	if len(results) == 0 {
		t.Error("expected portswigger results")
	}
}

func TestStarred(t *testing.T) {
	cat, err := resources.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Starred()) < 20 {
		t.Errorf("expected 20+ starred resources, got %d", len(cat.Starred()))
	}
}
