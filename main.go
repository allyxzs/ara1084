package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(sum Summary, lang string) {
	title := "ARA 1084 — Building Lab (demo, 2026-12-17)"
	if lang == "pt" {
		title = "ARA 1084 — Laboratório de Prédios (demo, 2026-12-17)"
	} else if lang == "es" {
		title = "ARA 1084 — Laboratorio de Edificios (demo, 2026-12-17)"
	}
	fmt.Println(title)
	for _, r := range sum.Results {
		fmt.Printf("- %-28s %7.2f kWh/m2/yr  grade %s  comfort %.1f%%  total %.0f kWh/yr  CO2 %.0f kg/yr\n",
			r.Name, r.EnergyKWhM2, r.Grade, r.ComfortPct, r.TotalKWh, r.CO2KgYear)
	}
	fmt.Printf("best %s · saving vs worst %.1f%%\n", sum.Best, sum.SavingPct)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1084 1.0.0")
	case "demo":
		sum, err := SimulateAll(DemoScenarios())
		if err != nil {
			panic(err)
		}
		show(sum, lang)
	case "simulate", "simular":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1084 simulate exemplo/cenario.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		var body struct {
			Scenarios []Scenario `json:"scenarios"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			panic(err)
		}
		sum, err := SimulateAll(body.Scenarios)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(sum, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 1084 Building Lab at http://127.0.0.1:10840")
		if err := http.ListenAndServe("127.0.0.1:10840", handler()); err != nil {
			panic(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | simulate <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
