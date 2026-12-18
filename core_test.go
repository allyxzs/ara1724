package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoMath(t *testing.T) {
	r, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 12 || r.FastestIn != 191 {
		t.Fatalf("total/fastest = %d/%v", r.Total, r.FastestIn)
	}
	// first serves: 10, in: 7 -> 70%; second: 2/2 -> 100%
	if r.FirstPct != 70 || r.SecondPct != 100 {
		t.Fatalf("first/second = %v/%v", r.FirstPct, r.SecondPct)
	}
	if r.ByTarget["wide"].Total != 4 || r.ByTarget["t"].In != 4 {
		t.Fatalf("targets = %+v", r.ByTarget)
	}
	if r.Recommendation != "balanced" && r.Recommendation != "body" {
		t.Fatalf("recommendation = %s", r.Recommendation)
	}
}

func TestRecommendations(t *testing.T) {
	leaky := Input{Serves: []Serve{
		{"deuce", "wide", 150, false, "kick", true, false},
		{"ad", "t", 150, false, "kick", true, false},
		{"deuce", "body", 150, true, "kick", true, true},
		{"ad", "body", 180, true, "flat", false, true},
	}}
	r, _ := Analyze(leaky)
	if r.Recommendation != "second" {
		t.Fatalf("want second, got %s", r.Recommendation)
	}
}

func TestErrors(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("empty should fail")
	}
	bad := Input{Serves: []Serve{{"middle", "wide", 150, true, "flat", false, true}}}
	if _, err := Analyze(bad); err == nil {
		t.Fatal("bad side should fail")
	}
	bad2 := Input{Serves: []Serve{{"deuce", "wide", 999, true, "flat", false, true}}}
	if _, err := Analyze(bad2); err == nil {
		t.Fatal("bad speed should fail")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "WIDE") {
		t.Fatal("chart not deterministic")
	}
}

func TestExampleFile(t *testing.T) {
	data, err := os.ReadFile("exemplo/saques.json")
	if err != nil {
		t.Fatal(err)
	}
	var in Input
	if err := json.Unmarshal(data, &in); err != nil {
		t.Fatal(err)
	}
	r, err := Analyze(in)
	if err != nil || r.Total != 12 {
		t.Fatalf("example: %v total %d", err, r.Total)
	}
}
