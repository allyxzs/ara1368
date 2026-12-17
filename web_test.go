package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1368" || body["porta"] != float64(13680) {
		t.Fatalf("health %v", body)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	if s.Count != 8 || !s.Fictional || s.Hub == "" {
		t.Fatalf("demo %+v", s)
	}
}

func TestExploreEndpoint(t *testing.T) {
	payload := `{"festivals":[{"name":"A","month":6,"region":"X","traits":["bonfire","music"]},{"name":"B","month":6,"region":"Y","traits":["bonfire"]}],"from":"A","to":"B"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/explore", strings.NewReader(payload))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	if !s.PathFound || s.EdgeCount != 1 {
		t.Fatalf("summary %+v", s)
	}
}

func TestExploreRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ method, body string }{
		{"GET", ""},
		{"POST", "not json"},
		{"POST", `{"festivals":[]}`},
		{"POST", `{"festivals":[{"name":"A","month":99,"traits":[]}]}`},
	} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest(tc.method, "/api/explore", strings.NewReader(tc.body)))
		if rec.Code == 200 {
			t.Fatalf("%s %q: expected error status", tc.method, tc.body)
		}
	}
}

func dictKeys(t *testing.T, lang string) []string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^` + lang + `:\{(.*)\}[,;}]?$`)
	m := re.FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatalf("dictionary %s not found", lang)
	}
	keyRe := regexp.MustCompile(`([a-z]+):"`)
	keys := []string{}
	for _, km := range keyRe.FindAllStringSubmatch(m[1], -1) {
		keys = append(keys, km[1])
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualPage(t *testing.T) {
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 20 {
		t.Fatalf("too few i18n keys: %v", en)
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("key sets differ\nen %v\npt %v\nes %v", en, pt, es)
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1368-lang", "document.documentElement.lang", `lang="en"`} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ARA 1368") {
		t.Fatalf("index status %d", rec.Code)
	}
}

func TestReadmesExistAndLink(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	contents := map[string]string{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		contents[f] = string(raw)
		for _, want := range []string{"assets/demo.gif", "assets/logo.svg", "assets/print.png", "assets/grafico.svg", "13680"} {
			if !strings.Contains(contents[f], want) {
				t.Fatalf("%s missing %q", f, want)
			}
		}
	}
	for _, f := range files {
		for _, other := range files {
			if other != f && !strings.Contains(contents[f], other) {
				t.Fatalf("%s does not link %s", f, other)
			}
		}
	}
}
