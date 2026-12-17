package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoRanking(t *testing.T) {
	sum, err := SimulateAll(DemoScenarios())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Best != "Shading + insulation" {
		t.Fatalf("best = %s", sum.Best)
	}
	if sum.SavingPct <= 0 {
		t.Fatal("expected positive saving")
	}
}

func TestMonotonic(t *testing.T) {
	base := Scenario{Name: "x", AreaM2: 1000, Insulation: 2, Shading: 0, Occupancy: 100, ClimateC: 28}
	better := base
	better.Insulation = 9
	better.Shading = 80
	a, _ := Simulate(base)
	b, _ := Simulate(better)
	if !(b.EnergyKWhM2 < a.EnergyKWhM2 && b.ComfortPct > a.ComfortPct) {
		t.Fatalf("retrofit should cut energy and raise comfort: %+v vs %+v", a, b)
	}
}

func TestValidation(t *testing.T) {
	if _, err := Simulate(Scenario{Name: "x", AreaM2: 0}); err == nil {
		t.Fatal("area 0 must fail")
	}
	if _, err := Simulate(Scenario{Name: "x", AreaM2: 10, Insulation: 11}); err == nil {
		t.Fatal("insulation 11 must fail")
	}
	if _, err := SimulateAll(nil); err == nil {
		t.Fatal("empty must fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "estimated energy") {
		t.Fatal("chart not deterministic")
	}
}

func TestHandler(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":10840`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate",
		strings.NewReader(`{"scenarios":[{"name":"a","area_m2":100,"insulation":5,"shading":20,"occupancy":10,"climate_c":25}]}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"best":"a"`) {
		t.Fatalf("simulate: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatal("page")
	}
}

func TestPageTrilingualKeysEqual(t *testing.T) {
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1084-lang", "Building Lab", "Laboratório de Prédios", "Laboratorio de Edificios"} {
		if !strings.Contains(Page, marker) {
			t.Fatalf("missing %s", marker)
		}
	}
	for _, key := range []string{"{title:\"", "subtitle:\"", "bench:\"", "insulation:\"", "shading:\"", "occupancy:\"", "projection:\"", "energy:\"", "comfort:\"", "limits:\"", "ok:\"", "err:\""} {
		if strings.Count(Page, key) != 3 {
			t.Fatalf("key %s must exist in en/pt/es, found %d", key, strings.Count(Page, key))
		}
	}
}

func TestReadmesExistAndLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s incomplete", f)
		}
	}
}
