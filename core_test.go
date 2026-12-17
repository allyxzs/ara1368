package main

import (
	"strings"
	"testing"
)

func TestDemoHubAndCounts(t *testing.T) {
	s, err := DemoSummary()
	if err != nil {
		t.Fatal(err)
	}
	if !s.Fictional || s.ReferenceDate != "2026-12-17" || s.Count != 8 {
		t.Fatalf("demo meta: %+v", s)
	}
	if s.Hub != "Emberfall Gathering" || s.HubDegree != 6 {
		t.Fatalf("hub = %s degree %d, want Emberfall Gathering 6", s.Hub, s.HubDegree)
	}
	if s.EdgeCount != len(s.Edges) || s.EdgeCount == 0 {
		t.Fatalf("edge count %d vs %d", s.EdgeCount, len(s.Edges))
	}
}

func TestComponentsWithIsolated(t *testing.T) {
	s, _ := DemoSummary()
	if len(s.Components) != 2 || len(s.Components[0]) != 7 {
		t.Fatalf("components: %v", s.Components)
	}
	last := s.Components[1]
	if len(last) != 1 || last[0] != "Kite Hill Celebration" {
		t.Fatalf("isolated component: %v", last)
	}
}

func TestEdgesSharedTraits(t *testing.T) {
	s, _ := DemoSummary()
	found := false
	for _, e := range s.Edges {
		if e.Weight != len(e.Shared) || e.Weight == 0 {
			t.Fatalf("bad edge %+v", e)
		}
		if e.A == "River Lantern Night" && e.B == "Boat Blessing Day" {
			found = true
			if strings.Join(e.Shared, ",") != "boats,music,water" {
				t.Fatalf("shared = %v", e.Shared)
			}
		}
	}
	if !found {
		t.Fatal("expected River Lantern Night — Boat Blessing Day edge")
	}
}

func TestRareTraits(t *testing.T) {
	s, _ := DemoSummary()
	rare := map[string]string{}
	for _, r := range s.RareTraits {
		rare[r.Trait] = r.Festival
	}
	if rare["lanterns"] != "River Lantern Night" || rare["kites"] != "Kite Hill Celebration" {
		t.Fatalf("rare: %v", rare)
	}
	if _, ok := rare["music"]; ok {
		t.Fatal("music is common, must not be rare")
	}
	for _, tc := range s.TraitCounts {
		if tc.Trait == "music" && tc.Count != 4 {
			t.Fatalf("music count %d, want 4", tc.Count)
		}
	}
}

func TestBFSPath(t *testing.T) {
	s, _ := DemoSummary()
	want := "River Lantern Night|Emberfall Gathering|Drum Circle Solstice"
	if !s.PathFound || strings.Join(s.Path, "|") != want {
		t.Fatalf("path %v found %v", s.Path, s.PathFound)
	}
}

func TestNoPathAcrossComponents(t *testing.T) {
	s, err := Explore(DemoFestivals(), "Kite Hill Celebration", "Emberfall Gathering")
	if err != nil {
		t.Fatal(err)
	}
	if s.PathFound || len(s.Path) != 0 {
		t.Fatalf("expected no path, got %v", s.Path)
	}
}

func TestTraitNormalization(t *testing.T) {
	s, err := Explore([]Festival{
		{Name: "A", Month: 1, Traits: []string{" Music ", "music", "DANCE", ""}},
		{Name: "B", Month: 2, Traits: []string{"music"}},
	}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(s.Festivals[0].Traits, ",") != "dance,music" {
		t.Fatalf("traits %v", s.Festivals[0].Traits)
	}
	if s.EdgeCount != 1 || s.Edges[0].Weight != 1 {
		t.Fatalf("edges %+v", s.Edges)
	}
}

func TestValidationErrors(t *testing.T) {
	cases := [][]Festival{
		{},
		{{Name: " ", Month: 1}},
		{{Name: "A", Month: 0}},
		{{Name: "A", Month: 13}},
		{{Name: "A", Month: 1}, {Name: "a", Month: 2}},
	}
	for i, c := range cases {
		if _, err := Explore(c, "", ""); err == nil {
			t.Fatalf("case %d: expected error", i)
		}
	}
	if _, err := Explore(DemoFestivals(), "Nope", "Emberfall Gathering"); err == nil {
		t.Fatal("unknown from: expected error")
	}
	if _, err := Explore(DemoFestivals(), "Emberfall Gathering", ""); err == nil {
		t.Fatal("half path: expected error")
	}
}

func TestDeterministicAndChart(t *testing.T) {
	a, _ := DemoSummary()
	b, _ := DemoSummary()
	if ChartSVG(a) != ChartSVG(b) {
		t.Fatal("chart not deterministic")
	}
	svg := ChartSVG(a)
	for _, want := range []string{"Celebration Map", "Emberfall Gathering", "Fictional demo", "</svg>"} {
		if !strings.Contains(svg, want) {
			t.Fatalf("svg missing %q", want)
		}
	}
}
