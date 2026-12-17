package main

import (
	"fmt"
	"sort"
	"strings"
)

// Festival is one celebration described only by data the user supplies.
// Traits are generic labels chosen by the user (e.g. "music", "bonfire");
// the agent never asserts facts about real-world festivals.
type Festival struct {
	Name   string   `json:"name"`
	Month  int      `json:"month"`
	Region string   `json:"region"`
	Traits []string `json:"traits"`
}

type Edge struct {
	A      string   `json:"a"`
	B      string   `json:"b"`
	Shared []string `json:"shared"`
	Weight int      `json:"weight"`
}

type NodeStat struct {
	Name           string   `json:"name"`
	Month          int      `json:"month"`
	Region         string   `json:"region"`
	Traits         []string `json:"traits"`
	Degree         int      `json:"degree"`
	WeightedDegree int      `json:"weighted_degree"`
}

type TraitCount struct {
	Trait string `json:"trait"`
	Count int    `json:"count"`
}

type RareTrait struct {
	Trait    string `json:"trait"`
	Festival string `json:"festival"`
}

type Summary struct {
	ReferenceDate string       `json:"reference_date"`
	Fictional     bool         `json:"fictional"`
	Count         int          `json:"count"`
	EdgeCount     int          `json:"edge_count"`
	Festivals     []Festival   `json:"festivals"`
	Nodes         []NodeStat   `json:"nodes"`
	Edges         []Edge       `json:"edges"`
	Components    [][]string   `json:"components"`
	Hub           string       `json:"hub"`
	HubDegree     int          `json:"hub_degree"`
	TraitCounts   []TraitCount `json:"trait_counts"`
	RareTraits    []RareTrait  `json:"rare_traits"`
	PathFrom      string       `json:"path_from,omitempty"`
	PathTo        string       `json:"path_to,omitempty"`
	Path          []string     `json:"path"`
	PathFound     bool         `json:"path_found"`
}

func normalizeTraits(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

func validate(festivals []Festival) ([]Festival, error) {
	if len(festivals) == 0 {
		return nil, fmt.Errorf("at least one festival is required")
	}
	seen := map[string]bool{}
	out := make([]Festival, 0, len(festivals))
	for _, f := range festivals {
		f.Name = strings.TrimSpace(f.Name)
		f.Region = strings.TrimSpace(f.Region)
		if f.Name == "" {
			return nil, fmt.Errorf("festival name must not be empty")
		}
		key := strings.ToLower(f.Name)
		if seen[key] {
			return nil, fmt.Errorf("duplicate festival name: %s", f.Name)
		}
		seen[key] = true
		if f.Month < 1 || f.Month > 12 {
			return nil, fmt.Errorf("month of %s must be between 1 and 12", f.Name)
		}
		f.Traits = normalizeTraits(f.Traits)
		out = append(out, f)
	}
	return out, nil
}

// Explore builds the shared-trait graph and derives edges, degrees,
// connected components, the hub, rare traits and an optional BFS path.
// Every connection comes only from the traits supplied in the input.
func Explore(festivals []Festival, from, to string) (Summary, error) {
	fs, err := validate(festivals)
	if err != nil {
		return Summary{}, err
	}
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	if (from == "") != (to == "") {
		return Summary{}, fmt.Errorf("path needs both from and to")
	}
	byName := map[string]Festival{}
	for _, f := range fs {
		byName[f.Name] = f
	}
	if from != "" {
		if _, ok := byName[from]; !ok {
			return Summary{}, fmt.Errorf("unknown festival: %s", from)
		}
		if _, ok := byName[to]; !ok {
			return Summary{}, fmt.Errorf("unknown festival: %s", to)
		}
	}

	edges := []Edge{}
	adj := map[string][]string{}
	degree := map[string]int{}
	weighted := map[string]int{}
	for i := 0; i < len(fs); i++ {
		for j := i + 1; j < len(fs); j++ {
			shared := sharedTraits(fs[i].Traits, fs[j].Traits)
			if len(shared) == 0 {
				continue
			}
			edges = append(edges, Edge{A: fs[i].Name, B: fs[j].Name, Shared: shared, Weight: len(shared)})
			adj[fs[i].Name] = append(adj[fs[i].Name], fs[j].Name)
			adj[fs[j].Name] = append(adj[fs[j].Name], fs[i].Name)
			degree[fs[i].Name]++
			degree[fs[j].Name]++
			weighted[fs[i].Name] += len(shared)
			weighted[fs[j].Name] += len(shared)
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].A != edges[j].A {
			return edges[i].A < edges[j].A
		}
		return edges[i].B < edges[j].B
	})
	for k := range adj {
		sort.Strings(adj[k])
	}

	nodes := make([]NodeStat, 0, len(fs))
	for _, f := range fs {
		nodes = append(nodes, NodeStat{Name: f.Name, Month: f.Month, Region: f.Region,
			Traits: f.Traits, Degree: degree[f.Name], WeightedDegree: weighted[f.Name]})
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Degree != nodes[j].Degree {
			return nodes[i].Degree > nodes[j].Degree
		}
		if nodes[i].WeightedDegree != nodes[j].WeightedDegree {
			return nodes[i].WeightedDegree > nodes[j].WeightedDegree
		}
		return nodes[i].Name < nodes[j].Name
	})

	// Connected components (isolated festivals form their own component).
	visited := map[string]bool{}
	components := [][]string{}
	names := make([]string, 0, len(fs))
	for _, f := range fs {
		names = append(names, f.Name)
	}
	sort.Strings(names)
	for _, start := range names {
		if visited[start] {
			continue
		}
		comp := []string{}
		queue := []string{start}
		visited[start] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			comp = append(comp, cur)
			for _, nb := range adj[cur] {
				if !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}
		sort.Strings(comp)
		components = append(components, comp)
	}
	sort.Slice(components, func(i, j int) bool {
		if len(components[i]) != len(components[j]) {
			return len(components[i]) > len(components[j])
		}
		return components[i][0] < components[j][0]
	})

	// Trait frequency; a trait present in exactly one festival is "rare".
	counts := map[string]int{}
	owner := map[string]string{}
	for _, f := range fs {
		for _, t := range f.Traits {
			counts[t]++
			owner[t] = f.Name
		}
	}
	traitCounts := []TraitCount{}
	rare := []RareTrait{}
	for t, c := range counts {
		traitCounts = append(traitCounts, TraitCount{Trait: t, Count: c})
		if c == 1 {
			rare = append(rare, RareTrait{Trait: t, Festival: owner[t]})
		}
	}
	sort.Slice(traitCounts, func(i, j int) bool {
		if traitCounts[i].Count != traitCounts[j].Count {
			return traitCounts[i].Count > traitCounts[j].Count
		}
		return traitCounts[i].Trait < traitCounts[j].Trait
	})
	sort.Slice(rare, func(i, j int) bool { return rare[i].Trait < rare[j].Trait })

	path := []string{}
	found := false
	if from != "" {
		path, found = bfsPath(adj, from, to)
		if path == nil {
			path = []string{}
		}
	}

	return Summary{
		ReferenceDate: "2026-12-17",
		Count:         len(fs),
		EdgeCount:     len(edges),
		Festivals:     fs,
		Nodes:         nodes,
		Edges:         edges,
		Components:    components,
		Hub:           nodes[0].Name,
		HubDegree:     nodes[0].Degree,
		TraitCounts:   traitCounts,
		RareTraits:    rare,
		PathFrom:      from,
		PathTo:        to,
		Path:          path,
		PathFound:     found,
	}, nil
}

func sharedTraits(a, b []string) []string {
	set := map[string]bool{}
	for _, t := range a {
		set[t] = true
	}
	out := []string{}
	for _, t := range b {
		if set[t] {
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func bfsPath(adj map[string][]string, from, to string) ([]string, bool) {
	if from == to {
		return []string{from}, true
	}
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, nb := range adj[cur] {
			if _, ok := prev[nb]; ok {
				continue
			}
			prev[nb] = cur
			if nb == to {
				path := []string{to}
				for p := cur; p != ""; p = prev[p] {
					path = append([]string{p}, path...)
				}
				return path, true
			}
			queue = append(queue, nb)
		}
	}
	return nil, false
}

// DemoFestivals returns invented, generic festivals for the offline demo.
// They are fictional examples, not descriptions of real celebrations.
func DemoFestivals() []Festival {
	return []Festival{
		{Name: "Emberfall Gathering", Month: 6, Region: "Highlands", Traits: []string{"bonfire", "dance", "music", "sweets"}},
		{Name: "River Lantern Night", Month: 8, Region: "Riverbank", Traits: []string{"boats", "lanterns", "music", "water"}},
		{Name: "Harvest Moon Fair", Month: 9, Region: "Plains", Traits: []string{"crafts", "dance", "harvest", "sweets"}},
		{Name: "Masked Street Parade", Month: 2, Region: "Old Town", Traits: []string{"costumes", "dance", "masks", "music"}},
		{Name: "Boat Blessing Day", Month: 8, Region: "Coast", Traits: []string{"boats", "music", "water"}},
		{Name: "Sweet Corn Festival", Month: 6, Region: "Plains", Traits: []string{"bonfire", "harvest", "sweets"}},
		{Name: "Drum Circle Solstice", Month: 12, Region: "Highlands", Traits: []string{"bonfire", "dance", "drums"}},
		{Name: "Kite Hill Celebration", Month: 4, Region: "Hillcrest", Traits: []string{"kites", "picnic", "wind"}},
	}
}

const DemoFrom = "River Lantern Night"
const DemoTo = "Drum Circle Solstice"

func DemoSummary() (Summary, error) {
	s, err := Explore(DemoFestivals(), DemoFrom, DemoTo)
	s.Fictional = true
	return s, err
}
