package main

import "fmt"

// Deterministic service-box chart of the demo session.
func GraficoSVG() string {
	r, _ := Analyze(DemoInput())
	targets := []struct {
		key, label string
		x          float64
	}{{"wide", "WIDE", 210}, {"body", "BODY", 440}, {"t", "T", 670}}
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Service box targets">`
	s += `<rect width="880" height="460" fill="#120826"/>`
	s += `<text x="40" y="46" font-family="sans-serif" font-size="24" font-weight="700" fill="#f5f0ff">ARA 1724 — Service box targets</text>`
	s += fmt.Sprintf(`<text x="40" y="76" font-family="sans-serif" font-size="15" fill="#c4b5e8">first in %.0f%% · avg %.0f km/h · fastest %.0f km/h · won %.0f%%</text>`,
		r.FirstPct, r.AvgSpeedIn, r.FastestIn, r.WonPct)
	s += `<rect x="90" y="110" width="700" height="290" rx="16" fill="rgba(167,139,250,.12)" stroke="#f5f0ff" stroke-width="4"/>`
	s += `<path d="M440 110 V400 M90 255 H790" stroke="#f5f0ff" stroke-width="3"/>`
	for _, t := range targets {
		b := r.ByTarget[t.key]
		rad := 26 + b.InPct()*0.45
		s += fmt.Sprintf(`<circle cx="%.0f" cy="182" r="%.0f" fill="none" stroke="#a78bfa" stroke-width="5"/>`, t.x, rad)
		s += fmt.Sprintf(`<circle cx="%.0f" cy="182" r="11" fill="#f472b6"/>`, t.x)
		s += fmt.Sprintf(`<text x="%.0f" y="132" font-family="sans-serif" font-size="17" font-weight="700" fill="#c4b5e8" text-anchor="middle">%s</text>`, t.x, t.label)
		s += fmt.Sprintf(`<text x="%.0f" y="248" font-family="sans-serif" font-size="16" fill="#f5f0ff" text-anchor="middle">%d/%d in · %d won</text>`, t.x, b.In, b.Total, b.Won)
	}
	s += fmt.Sprintf(`<text x="265" y="345" font-family="sans-serif" font-size="17" fill="#c4b5e8" text-anchor="middle">DEUCE %.0f%% in</text>`, r.BySide["deuce"].InPct())
	s += fmt.Sprintf(`<text x="615" y="345" font-family="sans-serif" font-size="17" fill="#c4b5e8" text-anchor="middle">AD %.0f%% in</text>`, r.BySide["ad"].InPct())
	s += "</svg>\n"
	return s
}
