package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 2052 — Predictive Maintenance Lab. Standard library only.
const (
	Agente = "ara2052"
	Porta  = 20520
	Versao = "1.0.0"
	Accent = "#38bdf8"
	FieldA = "vibration_mm_s"
	FieldB = "temperature_c"
	FieldC = "trend_mm_s_month"
)

type Item struct {
	Name string  `json:"name"`
	A    float64 `json:"vibration_mm_s"`
	B    float64 `json:"temperature_c"`
	C    float64 `json:"trend_mm_s_month"`
}

type Scored struct {
	Name  string  `json:"name"`
	A     float64 `json:"vibration_mm_s"`
	B     float64 `json:"temperature_c"`
	C     float64 `json:"trend_mm_s_month"`
	Score float64 `json:"score"`
	Band  string  `json:"band"`
}

type Summary struct {
	Agente  string   `json:"agente"`
	Porta   int      `json:"porta"`
	Items   []Scored `json:"items"`
	Average float64  `json:"average"`
	Top     string   `json:"top"`
	Count   int      `json:"count"`
}

var demoItems = []Item{
	{Name: "Compressor C-2", A: 9.8, B: 96, C: 2.4},
	{Name: "Cooling fan F-7", A: 6.1, B: 71, C: 1.2},
	{Name: "Lathe spindle", A: 4.3, B: 63, C: 0.6},
	{Name: "Conveyor drive", A: 7.7, B: 84, C: 1.8},
	{Name: "Pump P-11", A: 5.2, B: 77, C: 0.9},
	{Name: "Gearbox G-3", A: 11.2, B: 108, C: 2.9},
}

func band(score float64) string {
	switch {
	case score >= 75:
		return "high"
	case score >= 55:
		return "moderate"
	case score >= 35:
		return "watch"
	default:
		return "low"
	}
}

func norm(v, cap float64, invert bool) float64 {
	x := v / cap
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	if invert {
		return 1 - x
	}
	return x
}

func scoreItem(it Item) float64 {
	total := 0.5*norm(it.A, 12, false) +
		0.3*norm(it.B, 120, false) +
		0.2*norm(it.C, 3, false)
	return math.Round((total*100+1e-9)*10) / 10
}

func analyze(items []Item) (Summary, error) {
	if len(items) == 0 {
		return Summary{}, fmt.Errorf("items must be a non-empty list")
	}
	out := make([]Scored, 0, len(items))
	sum := 0.0
	for _, it := range items {
		if strings.TrimSpace(it.Name) == "" {
			return Summary{}, fmt.Errorf("each item needs a name")
		}
		s := scoreItem(it)
		sum += s
		out = append(out, Scored{Name: it.Name, A: it.A, B: it.B, C: it.C, Score: s, Band: band(s)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Name < out[j].Name
	})
	avg := math.Round((sum/float64(len(out))+1e-9)*10) / 10
	return Summary{Agente: Agente, Porta: Porta, Items: out, Average: avg, Top: out[0].Name, Count: len(out)}, nil
}

func demo() Summary {
	s, _ := analyze(demoItems)
	return s
}

var titles = map[string]string{
	"en": "ARA 2052 — Predictive Maintenance Lab",
	"pt": "ARA 2052 — Laboratório de Manutenção Preditiva",
	"es": "ARA 2052 — Laboratorio de Mantenimiento Predictivo",
}

func report(s Summary, lang string) string {
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s (demo, 2026-12-18)\n", title)
	for _, r := range s.Items {
		fmt.Fprintf(&b, "- %-22s %5.1f  %s\n", r.Name, r.Score, r.Band)
	}
	fmt.Fprintf(&b, "average %.1f · top %s · %d items", s.Average, s.Top, s.Count)
	return b.String()
}
