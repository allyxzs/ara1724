package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reportJSON(r Report) map[string]any {
	bucket := func(b Bucket) string { return fmt.Sprintf("%d/%d · %d", b.In, b.Total, b.Won) }
	return map[string]any{
		"metrics": []map[string]string{
			{"k": "first", "v": fmt.Sprintf("%.0f%%", r.FirstPct)},
			{"k": "speed", "v": fmt.Sprintf("%.0f km/h", r.AvgSpeedIn)},
			{"k": "fastest", "v": fmt.Sprintf("%.0f km/h", r.FastestIn)},
			{"k": "won", "v": fmt.Sprintf("%.0f%%", r.WonPct)},
		},
		"rows": []map[string]string{
			{"k": "total", "v": fmt.Sprintf("%d", r.Total)},
			{"k": "second", "v": fmt.Sprintf("%.0f%%", r.SecondPct)},
			{"k": "wide", "v": bucket(r.ByTarget["wide"])},
			{"k": "body", "v": bucket(r.ByTarget["body"])},
			{"k": "t", "v": bucket(r.ByTarget["t"])},
			{"k": "deuce", "v": fmt.Sprintf("%.0f%%", r.BySide["deuce"].InPct())},
			{"k": "ad", "v": fmt.Sprintf("%.0f%%", r.BySide["ad"].InPct())},
			{"k": "spin", "v": spinString(r.SpinMix)},
			{"k": "warning", "v": "@rec_" + r.Recommendation},
		},
		"hero": map[string]any{
			"values": []float64{r.ByTarget["wide"].InPct(), r.ByTarget["body"].InPct(),
				r.ByTarget["t"].InPct(), r.BySide["deuce"].InPct(), r.BySide["ad"].InPct()},
			"labels": []string{"wide", "body", "t", "deuce", "ad"},
		},
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1724","porta":17240}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		rep, _ := Analyze(DemoInput())
		writeJSON(w, reportJSON(rep))
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		rep, err := Analyze(in)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, reportJSON(rep))
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1724 Tennis Serve Lab at http://127.0.0.1:17240")
	return http.ListenAndServe("127.0.0.1:17240", handler())
}
