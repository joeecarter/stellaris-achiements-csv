package main

import (
	"bytes"
	_ "embed"
	"testing"

	"github.com/antchfx/htmlquery"
)

//go:embed testdata/Achievements.html
var achievementsHTML []byte

const expectedAchievementCount = 211

func TestParseAchievements(t *testing.T) {
	doc, err := htmlquery.Parse(bytes.NewReader(achievementsHTML))
	if err != nil {
		t.Fatalf("failed to parse HTML: %v", err)
	}

	achievements, err := parseAchievements(doc)
	if err != nil {
		t.Fatalf("parseAchievements failed: %v", err)
	}

	if len(achievements) != expectedAchievementCount {
		t.Errorf("expected %d achievements, got %d", expectedAchievementCount, len(achievements))
	}

	for _, a := range achievements {
		if a.Name == "" {
			t.Errorf("achievement has empty name: %+v", a)
		}
		if a.ImageURL == "" {
			t.Errorf("achievement %q has empty image_url", a.Name)
		}
		if a.Description == "" {
			t.Errorf("achievement %q has empty description", a.Name)
		}
		if a.Requirements == "" {
			t.Errorf("achievement %q has empty requirements", a.Name)
		}
		if a.Hints == "" {
			t.Errorf("achievement %q has empty hints", a.Name)
		}
		if a.Difficulty == "" {
			t.Errorf("achievement %q has empty difficulty", a.Name)
		}
		if a.Version == "" {
			t.Errorf("achievement %q has empty version", a.Name)
		}
		if a.DLC == "" {
			t.Errorf("achievement %q has empty dlc", a.Name)
		}
	}
}
