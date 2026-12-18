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
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1724"`) ||
		!strings.Contains(rec.Body.String(), `"porta":17240`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "metrics") {
		t.Fatalf("demo = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	body := strings.NewReader(`{"serves":[{"side":"deuce","target":"t","speed_kmh":180,"in":true,"spin":"flat","second":false,"won":true}]}`)
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", body))
	if rec.Code != 200 {
		t.Fatalf("post = %d %s", rec.Code, rec.Body.String())
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"localStorage", "ara1724-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	m := regexp.MustCompile("(?s)const I18N = (\\{.*?\\});\\nlet lang").FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dict); err != nil {
		t.Fatal(err)
	}
	if len(dict["en"]) != len(dict["pt"]) || len(dict["en"]) != len(dict["es"]) || len(dict["en"]) < 20 {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(dict["en"]), len(dict["pt"]), len(dict["es"]))
	}
	for k := range dict["en"] {
		if _, ok := dict["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := dict["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
