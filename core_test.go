package main

import (
	"os"
	"strings"
	"testing"
)

func TestRoleStatus(t *testing.T) {
	cases := []struct {
		r Role
		s string
	}{
		{Role{Openings: 3, Filled: 3, TargetDays: 30, AvgDays: 45}, "complete"},
		{Role{Openings: 3, Filled: 1, TargetDays: 30, AvgDays: 28}, "ontrack"},
		{Role{Openings: 3, Filled: 1, TargetDays: 30, AvgDays: 41}, "late"},
		{Role{Openings: 3, Filled: 1, TargetDays: 30, AvgDays: 46}, "critical"},
	}
	for _, c := range cases {
		if s := RoleStatus(c.r); s != c.s {
			t.Errorf("%+v: %s != %s", c.r, s, c.s)
		}
	}
}

func TestPanelDemo(t *testing.T) {
	p, err := BuildPanel(DemoRoles())
	if err != nil {
		t.Fatal(err)
	}
	if p.TotalOpenings != 33 || p.TotalFilled != 20 || p.TotalOpen != 13 {
		t.Fatalf("totals %+v", p)
	}
	if p.FillRatePct != 60.61 || p.GoalProgressPct != 60.61 {
		t.Fatalf("fill rate %v", p.FillRatePct)
	}
	if p.AvgDays != 32.48 || p.TargetDays != 30.12 || p.DaysDelta != 2.36 {
		t.Fatalf("days avg %v target %v delta %v", p.AvgDays, p.TargetDays, p.DaysDelta)
	}
	if p.LateRoles != 3 || p.CompleteRoles != 1 || len(p.Late) != 3 {
		t.Fatalf("late %d complete %d", p.LateRoles, p.CompleteRoles)
	}
	if p.Late[0].Title != "Data Analyst" {
		t.Fatalf("most urgent first, got %s", p.Late[0].Title)
	}
	if p.TotalCandidates != 893 || p.CandidatesPerOpen != 68.69 {
		t.Fatalf("candidates %d per open %v", p.TotalCandidates, p.CandidatesPerOpen)
	}
	if len(p.Departments) != 5 || p.Departments[0].Department != "Data" {
		t.Fatalf("departments %+v", p.Departments)
	}
	for _, d := range p.Departments {
		if d.Department == "Engineering" && (d.Openings != 8 || d.Filled != 4 || d.FillRatePct != 50 || d.LateRoles != 2) {
			t.Fatalf("engineering %+v", d)
		}
	}
}

func TestPanelErrors(t *testing.T) {
	if _, err := BuildPanel(nil); err == nil {
		t.Fatal("empty should fail")
	}
	bad := []Role{
		{Title: "", Department: "X", Openings: 1, TargetDays: 10},
		{Title: "A", Department: "", Openings: 1, TargetDays: 10},
		{Title: "A", Department: "X", Openings: 0, TargetDays: 10},
		{Title: "A", Department: "X", Openings: 2, Filled: 3, TargetDays: 10},
		{Title: "A", Department: "X", Openings: 2, Filled: -1, TargetDays: 10},
		{Title: "A", Department: "X", Openings: 2, TargetDays: 0},
		{Title: "A", Department: "X", Openings: 2, TargetDays: 10, AvgDays: -1},
		{Title: "A", Department: "X", Openings: 2, TargetDays: 10, Candidates: -5},
	}
	for i, r := range bad {
		if _, err := BuildPanel([]Role{r}); err == nil {
			t.Errorf("bad case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRoles()), ChartSVG(DemoRoles())
	if a != b || !strings.Contains(a, "Data Analyst") || !strings.Contains(a, "60.61%") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1272-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "fillrate", "goalnote", "filled", "open", "avgdays",
		"targetdays", "delta", "lateroles", "candidates", "peropen", "timenote", "departments",
		"roles", "try", "tryhint", "run", "limits", "complete", "ontrack", "late", "critical",
		"days", "vs", "ok", "err"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
