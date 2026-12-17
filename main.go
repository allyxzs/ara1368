package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var cliText = map[string]map[string]string{
	"en": {"title": "ARA 1368 — Popular Festival Explorer (fictional demo, 2026-12-17)",
		"titleExplore": "ARA 1368 — Popular Festival Explorer (your data, 2026-12-17)",
		"hub":          "most connected", "degree": "degree", "connections": "connections",
		"groups": "groups", "rare": "rare traits (curiosities from the data)",
		"path": "path", "nopath": "no path", "month": "month",
		"note": "Connections derive only from the traits supplied; this is not an ethnographic source and asserts no real origin or historical relation between festivals."},
	"pt": {"title": "ARA 1368 — Explorador de Festas Populares (demo fictícia, 2026-12-17)",
		"titleExplore": "ARA 1368 — Explorador de Festas Populares (seus dados, 2026-12-17)",
		"hub":          "mais conectada", "degree": "grau", "connections": "conexões",
		"groups": "grupos", "rare": "traços raros (curiosidades dos dados)",
		"path": "caminho", "nopath": "sem caminho", "month": "mês",
		"note": "As conexões derivam só dos traços fornecidos; não é fonte etnográfica nem afirma origem ou relação histórica real entre festas."},
	"es": {"title": "ARA 1368 — Explorador de Fiestas Populares (demo ficticia, 2026-12-17)",
		"titleExplore": "ARA 1368 — Explorador de Fiestas Populares (tus datos, 2026-12-17)",
		"hub":          "más conectada", "degree": "grado", "connections": "conexiones",
		"groups": "grupos", "rare": "rasgos raros (curiosidades de los datos)",
		"path": "camino", "nopath": "sin camino", "month": "mes",
		"note": "Las conexiones derivan solo de los rasgos aportados; no es una fuente etnográfica ni afirma origen o relación histórica real entre fiestas."},
}

func printSummary(s Summary, lang string, demo bool) {
	t := cliText[lang]
	if demo {
		fmt.Println(t["title"])
	} else {
		fmt.Println(t["titleExplore"])
	}
	for _, n := range s.Nodes {
		fmt.Printf("- %-24s %s %2d  %-12s %s %d  [%s]\n",
			n.Name, t["month"], n.Month, n.Region, t["degree"], n.Degree, strings.Join(n.Traits, ", "))
	}
	fmt.Printf("%s: %s (%s %d) · %d %s · %d %s\n",
		t["hub"], s.Hub, t["degree"], s.HubDegree, s.EdgeCount, t["connections"], len(s.Components), t["groups"])
	rare := make([]string, 0, len(s.RareTraits))
	for _, r := range s.RareTraits {
		rare = append(rare, r.Trait+" ("+r.Festival+")")
	}
	fmt.Printf("%s: %s\n", t["rare"], strings.Join(rare, ", "))
	if s.PathFrom != "" {
		if s.PathFound {
			fmt.Printf("%s: %s\n", t["path"], strings.Join(s.Path, " -> "))
		} else {
			fmt.Printf("%s: %s (%s -> %s)\n", t["path"], t["nopath"], s.PathFrom, s.PathTo)
		}
	}
	fmt.Println(t["note"])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" || args[i+1] == "en" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func positional(args []string) []string {
	out := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}

type exploreRequest struct {
	Festivals []Festival `json:"festivals"`
	From      string     `json:"from"`
	To        string     `json:"to"`
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := positional(os.Args[1:])
	lang := langArg(os.Args[1:])
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1368 1.0.0")
	case "demo":
		s, err := DemoSummary()
		if err != nil {
			fail(err)
		}
		printSummary(s, lang, true)
	case "explore", "explorar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1368 explore exemplo/festas.json [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var req exploreRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fail(err)
		}
		s, err := Explore(req.Festivals, req.From, req.To)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang, false)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := DemoSummary()
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | explore <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
