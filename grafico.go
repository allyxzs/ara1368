package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// ChartSVG draws the demo celebration map: nodes on a ring, one line per
// shared-trait edge, node radius growing with degree. Deterministic.
func ChartSVG(s Summary) string {
	const w, h = 960, 620
	cx, cy, radius := float64(w)/2, float64(h)/2+16, 218.0
	pos := map[string][2]float64{}
	deg := map[string]int{}
	for _, n := range s.Nodes {
		deg[n.Name] = n.Degree
	}
	for i, f := range s.Festivals {
		ang := -math.Pi/2 + 2*math.Pi*float64(i)/float64(len(s.Festivals))
		pos[f.Name] = [2]float64{cx + radius*math.Cos(ang), cy + radius*0.82*math.Sin(ang)}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<defs><radialGradient id="bg" cx="50%" cy="42%" r="75%"><stop offset="0%" stop-color="#3a1c07"/><stop offset="60%" stop-color="#1d1007"/><stop offset="100%" stop-color="#120a05"/></radialGradient></defs>` + "\n")
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="url(#bg)"/>`+"\n", w, h)
	for _, r := range []float64{90, 160, 230} {
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#fb923c" stroke-opacity="0.14" stroke-dasharray="3 7"/>`+"\n", cx, cy, r)
	}
	b.WriteString(`<text x="48" y="56" font-family="sans-serif" font-size="30" font-weight="800" fill="#fff7ed">ARA 1368 — Celebration Map</text>` + "\n")
	b.WriteString(`<text x="48" y="84" font-family="sans-serif" font-size="15" fill="#fdba74">Fictional demo festivals · lines = shared traits supplied in the data · 2026-12-17</text>` + "\n")
	for _, e := range s.Edges {
		p, q := pos[e.A], pos[e.B]
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#f97316" stroke-opacity="0.55" stroke-width="%d"/>`+"\n",
			p[0], p[1], q[0], q[1], 1+e.Weight)
	}
	for _, f := range s.Festivals {
		p := pos[f.Name]
		r := 13 + float64(deg[f.Name])*2.4
		fill := "#f97316"
		if f.Name == s.Hub {
			fill = "#fbbf24"
		}
		if deg[f.Name] == 0 {
			fill = "#78716c"
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" fill-opacity="0.9" stroke="#ffedd5" stroke-width="2"/>`+"\n", p[0], p[1], r, fill)
		anchor := "middle"
		tx := p[0]
		if p[0] < cx-140 {
			anchor, tx = "end", p[0]-r-8
		} else if p[0] > cx+140 {
			anchor, tx = "start", p[0]+r+8
		}
		ty := p[1] + 5
		if anchor == "middle" && p[1] < cy {
			ty = p[1] - r - 10
		} else if anchor == "middle" {
			ty = p[1] + r + 20
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="%s" font-family="sans-serif" font-size="14" font-weight="700" fill="#ffedd5">%s</text>`+"\n",
			tx, ty, anchor, html.EscapeString(f.Name))
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="800" fill="#431407">%d</text>`+"\n", p[0], p[1]+4, deg[f.Name])
	}
	fmt.Fprintf(&b, `<text x="48" y="%d" font-family="sans-serif" font-size="14" fill="#fdba74">Hub: %s (degree %d) · %d festivals · %d connections · %d groups</text>`+"\n",
		h-28, html.EscapeString(s.Hub), s.HubDegree, s.Count, s.EdgeCount, len(s.Components))
	b.WriteString("</svg>\n")
	return b.String()
}
