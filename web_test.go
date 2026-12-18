package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1808"`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 {
		t.Fatalf("demo: %d", rec.Code)
	}
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
}

func TestPostEndpoint(t *testing.T) {
	h := handler()
	body := strings.NewReader(`{"distance_km": 640, "battery_kwh": 62, "consumption_kwh_100km": 17.5, "start_soc": 90, "min_soc": 10, "target_soc": 80, "charge_power_kw": 120, "price_per_kwh": 0.45, "avg_speed_kmh": 95}`)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", body))
	if rec.Code != 200 {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader("{}")))
	if rec.Code != 400 {
		t.Fatalf("empty post should be 400, got %d", rec.Code)
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1808-lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	// Same i18n key set in the three dictionaries.
	re := regexp.MustCompile(`"(en|pt|es)":\{([^}]*)\}`)
	keyRe := regexp.MustCompile(`"([A-Za-z_0-9]+)":`)
	sets := map[string]map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(pageHTML, -1) {
		sets[m[1]] = map[string]bool{}
		for _, k := range keyRe.FindAllStringSubmatch(m[2], -1) {
			sets[m[1]][k[1]] = true
		}
	}
	if len(sets) != 3 {
		t.Fatalf("want 3 dictionaries, got %d", len(sets))
	}
	for k := range sets["en"] {
		if !sets["pt"][k] || !sets["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(sets["en"]) != len(sets["pt"]) || len(sets["en"]) != len(sets["es"]) {
		t.Fatal("dictionary sizes differ")
	}
}

func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if f != link && !strings.Contains(string(data), link) {
				t.Fatalf("%s does not link %s", f, link)
			}
		}
	}
}
