package main

import (
	"fmt"
	"math"
	"sort"
)

// Tennis serve core: first/second serve percentages, speed in, success and
// points won by target (wide/body/T) and side (deuce/ad), spin mix and a
// next-block recommendation. Local only, standard library only.

type Serve struct {
	Side     string  `json:"side"`   // deuce|ad
	Target   string  `json:"target"` // wide|body|t
	SpeedKmh float64 `json:"speed_kmh"`
	In       bool    `json:"in"`
	Spin     string  `json:"spin"` // flat|slice|kick
	Second   bool    `json:"second"`
	Won      bool    `json:"won"`
}

type Input struct {
	Serves []Serve `json:"serves"`
}

type Bucket struct {
	Total int
	In    int
	Won   int
}

func (b Bucket) InPct() float64 {
	if b.Total == 0 {
		return 0
	}
	return float64(b.In) / float64(b.Total) * 100
}

type Report struct {
	Total       int
	FirstPct    float64
	SecondPct   float64
	AvgSpeedIn  float64
	FastestIn   float64
	WonPct      float64
	ByTarget    map[string]Bucket
	BySide      map[string]Bucket
	SpinMix     map[string]int
	Recommendation string
	Lines       []string
}

func Analyze(in Input) (Report, error) {
	if len(in.Serves) == 0 {
		return Report{}, fmt.Errorf("no serves")
	}
	r := Report{ByTarget: map[string]Bucket{}, BySide: map[string]Bucket{}, SpinMix: map[string]int{}}
	var first, second Bucket
	speedSum, speedN := 0.0, 0
	won := 0
	for _, s := range in.Serves {
		if s.Side != "deuce" && s.Side != "ad" {
			return Report{}, fmt.Errorf("side must be deuce|ad")
		}
		if s.Target != "wide" && s.Target != "body" && s.Target != "t" {
			return Report{}, fmt.Errorf("target must be wide|body|t")
		}
		if s.Spin != "flat" && s.Spin != "slice" && s.Spin != "kick" {
			return Report{}, fmt.Errorf("spin must be flat|slice|kick")
		}
		if s.SpeedKmh < 40 || s.SpeedKmh > 280 {
			return Report{}, fmt.Errorf("speed_kmh must be 40..280")
		}
		r.Total++
		b := r.ByTarget[s.Target]
		b.Total++
		if s.In {
			b.In++
		}
		if s.Won {
			b.Won++
			won++
		}
		r.ByTarget[s.Target] = b
		sd := r.BySide[s.Side]
		sd.Total++
		if s.In {
			sd.In++
		}
		if s.Won {
			sd.Won++
		}
		r.BySide[s.Side] = sd
		r.SpinMix[s.Spin]++
		if s.Second {
			second.Total++
			if s.In {
				second.In++
			}
		} else {
			first.Total++
			if s.In {
				first.In++
			}
		}
		if s.In {
			speedSum += s.SpeedKmh
			speedN++
			if s.SpeedKmh > r.FastestIn {
				r.FastestIn = s.SpeedKmh
			}
		}
	}
	r.FirstPct = first.InPct()
	r.SecondPct = second.InPct()
	if speedN > 0 {
		r.AvgSpeedIn = speedSum / float64(speedN)
	}
	r.WonPct = float64(won) / float64(r.Total) * 100
	switch {
	case second.Total > 0 && r.SecondPct < 70:
		r.Recommendation = "second"
	case r.ByTarget["body"].Total*4 < r.Total:
		r.Recommendation = "body"
	case math.Abs(r.BySide["deuce"].InPct()-r.BySide["ad"].InPct()) > 18:
		r.Recommendation = "side"
	default:
		r.Recommendation = "balanced"
	}
	r.Lines = []string{
		fmt.Sprintf("%d serves · first in %.0f%% · second in %.0f%% · points won %.0f%%", r.Total, r.FirstPct, r.SecondPct, r.WonPct),
		fmt.Sprintf("avg speed in %.0f km/h · fastest in %.0f km/h", r.AvgSpeedIn, r.FastestIn),
		fmt.Sprintf("wide %d/%d in · body %d/%d in · T %d/%d in",
			r.ByTarget["wide"].In, r.ByTarget["wide"].Total,
			r.ByTarget["body"].In, r.ByTarget["body"].Total,
			r.ByTarget["t"].In, r.ByTarget["t"].Total),
		fmt.Sprintf("deuce in %.0f%% · ad in %.0f%% · spin %s", r.BySide["deuce"].InPct(), r.BySide["ad"].InPct(), spinString(r.SpinMix)),
		"next block: " + r.Recommendation,
	}
	return r, nil
}

func spinString(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	s := ""
	for i, k := range keys {
		if i > 0 {
			s += " "
		}
		s += fmt.Sprintf("%s:%d", k, m[k])
	}
	return s
}

func DemoInput() Input {
	return Input{Serves: []Serve{
		{"deuce", "wide", 188, true, "flat", false, true},
		{"ad", "t", 176, true, "slice", false, true},
		{"deuce", "body", 171, true, "kick", false, false},
		{"ad", "wide", 183, false, "flat", false, false},
		{"ad", "body", 142, true, "kick", true, true},
		{"deuce", "t", 191, true, "flat", false, true},
		{"deuce", "wide", 179, false, "slice", false, false},
		{"deuce", "body", 138, true, "kick", true, false},
		{"ad", "t", 185, true, "flat", false, true},
		{"ad", "wide", 174, true, "slice", false, true},
		{"deuce", "t", 168, true, "slice", false, false},
		{"ad", "body", 166, false, "flat", false, false},
	}}
}
