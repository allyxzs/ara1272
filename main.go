package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printPanel(p Panel, lang string) {
	titles := map[string]string{
		"en": "ARA 1272 — Recruitment Panel (demo, 2026-12-17)",
		"pt": "ARA 1272 — Painel de Recrutamento (demo, 2026-12-17)",
		"es": "ARA 1272 — Panel de Reclutamiento (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range p.Roles {
		fmt.Printf("- %-22s %-12s %d/%d filled (%5.1f%%)  avg %4.0fd vs target %4.0fd (%+0.0fd)  %-8s %d candidates\n",
			r.Title, r.Department, r.Filled, r.Openings, r.FillRatePct,
			r.AvgDays, r.TargetDays, r.DaysDelta, r.Status, r.Candidates)
	}
	fmt.Printf("openings %d · filled %d · open %d · fill rate %.2f%% · avg time to hire %.2fd vs target %.2fd (%+0.2fd) · %d late roles · %d candidates (%.2f per open role)\n",
		p.TotalOpenings, p.TotalFilled, p.TotalOpen, p.FillRatePct,
		p.AvgDays, p.TargetDays, p.DaysDelta, p.LateRoles,
		p.TotalCandidates, p.CandidatesPerOpen)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1272 1.0.0")
	case "demo":
		p, err := BuildPanel(DemoRoles())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPanel(p, lang)
	case "panel", "painel":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1272 panel exemplo/roles.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req panelRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		p, err := BuildPanel(req.Roles)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPanel(p, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRoles())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | panel <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
