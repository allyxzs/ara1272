package main

import (
	"fmt"
	"math"
	"sort"
)

// Role is one hiring line: openings to fill, how many are already filled,
// the time-to-hire target in days, the current average, and candidates in pipeline.
type Role struct {
	Title      string  `json:"title"`
	Department string  `json:"department"`
	Openings   int     `json:"openings"`
	Filled     int     `json:"filled"`
	TargetDays float64 `json:"target_days"`
	AvgDays    float64 `json:"avg_days"`
	Candidates int     `json:"candidates"`
}

type RoleReport struct {
	Title             string  `json:"title"`
	Department        string  `json:"department"`
	Openings          int     `json:"openings"`
	Filled            int     `json:"filled"`
	Open              int     `json:"open"`
	FillRatePct       float64 `json:"fill_rate_pct"`
	TargetDays        float64 `json:"target_days"`
	AvgDays           float64 `json:"avg_days"`
	DaysDelta         float64 `json:"days_delta"` // avg - target; positive = slower than goal
	Status            string  `json:"status"`     // complete|ontrack|late|critical
	Candidates        int     `json:"candidates"`
	CandidatesPerOpen float64 `json:"candidates_per_open"`
}

type DepartmentReport struct {
	Department  string  `json:"department"`
	Openings    int     `json:"openings"`
	Filled      int     `json:"filled"`
	Open        int     `json:"open"`
	FillRatePct float64 `json:"fill_rate_pct"`
	LateRoles   int     `json:"late_roles"`
}

type Panel struct {
	Agent             string             `json:"agent"`
	Date              string             `json:"date"`
	RoleCount         int                `json:"role_count"`
	TotalOpenings     int                `json:"total_openings"`
	TotalFilled       int                `json:"total_filled"`
	TotalOpen         int                `json:"total_open"`
	FillRatePct       float64            `json:"fill_rate_pct"`
	GoalProgressPct   float64            `json:"goal_progress_pct"` // share of openings already filled
	AvgDays           float64            `json:"avg_days"`          // openings-weighted mean time to hire
	TargetDays        float64            `json:"target_days"`       // openings-weighted mean target
	DaysDelta         float64            `json:"days_delta"`
	TotalCandidates   int                `json:"total_candidates"`
	CandidatesPerOpen float64            `json:"candidates_per_open"`
	LateRoles         int                `json:"late_roles"`
	CompleteRoles     int                `json:"complete_roles"`
	Departments       []DepartmentReport `json:"departments"`
	Roles             []RoleReport       `json:"roles"`
	Late              []RoleReport       `json:"late"`
}

// RoleStatus classifies a role against its time-to-hire target.
// complete: every opening filled. critical: still open and average time
// above 1.5x the target. late: still open and above target. ontrack otherwise.
func RoleStatus(r Role) string {
	switch {
	case r.Filled >= r.Openings:
		return "complete"
	case r.TargetDays > 0 && r.AvgDays > 1.5*r.TargetDays:
		return "critical"
	case r.AvgDays > r.TargetDays:
		return "late"
	default:
		return "ontrack"
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func pct(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return round2(float64(part) / float64(total) * 100)
}

// BuildPanel computes fill rates, time-to-hire vs target, late roles and
// goal progress from the roles you provide. Pure and deterministic.
func BuildPanel(roles []Role) (Panel, error) {
	if len(roles) == 0 {
		return Panel{}, fmt.Errorf("no roles")
	}
	p := Panel{Agent: "ara1272", Date: "2026-12-17", RoleCount: len(roles), Late: []RoleReport{}}
	depts := map[string]*DepartmentReport{}
	var weightedAvg, weightedTarget float64
	for _, r := range roles {
		if r.Title == "" {
			return Panel{}, fmt.Errorf("role without title")
		}
		if r.Department == "" {
			return Panel{}, fmt.Errorf("role %s without department", r.Title)
		}
		if r.Openings <= 0 {
			return Panel{}, fmt.Errorf("role %s must have openings > 0", r.Title)
		}
		if r.Filled < 0 || r.Filled > r.Openings {
			return Panel{}, fmt.Errorf("role %s filled must be between 0 and openings", r.Title)
		}
		if r.TargetDays <= 0 || r.AvgDays < 0 || r.Candidates < 0 {
			return Panel{}, fmt.Errorf("negative or zero target value in %s", r.Title)
		}
		open := r.Openings - r.Filled
		rep := RoleReport{
			Title: r.Title, Department: r.Department, Openings: r.Openings,
			Filled: r.Filled, Open: open, FillRatePct: pct(r.Filled, r.Openings),
			TargetDays: r.TargetDays, AvgDays: r.AvgDays,
			DaysDelta: round2(r.AvgDays - r.TargetDays), Status: RoleStatus(r),
			Candidates: r.Candidates,
		}
		if open > 0 {
			rep.CandidatesPerOpen = round2(float64(r.Candidates) / float64(open))
		}
		p.Roles = append(p.Roles, rep)
		if rep.Status == "late" || rep.Status == "critical" {
			p.Late = append(p.Late, rep)
			p.LateRoles++
		}
		if rep.Status == "complete" {
			p.CompleteRoles++
		}
		p.TotalOpenings += r.Openings
		p.TotalFilled += r.Filled
		p.TotalCandidates += r.Candidates
		weightedAvg += r.AvgDays * float64(r.Openings)
		weightedTarget += r.TargetDays * float64(r.Openings)
		d, ok := depts[r.Department]
		if !ok {
			d = &DepartmentReport{Department: r.Department}
			depts[r.Department] = d
		}
		d.Openings += r.Openings
		d.Filled += r.Filled
		if rep.Status == "late" || rep.Status == "critical" {
			d.LateRoles++
		}
	}
	p.TotalOpen = p.TotalOpenings - p.TotalFilled
	p.FillRatePct = pct(p.TotalFilled, p.TotalOpenings)
	p.GoalProgressPct = p.FillRatePct
	p.AvgDays = round2(weightedAvg / float64(p.TotalOpenings))
	p.TargetDays = round2(weightedTarget / float64(p.TotalOpenings))
	p.DaysDelta = round2(p.AvgDays - p.TargetDays)
	if p.TotalOpen > 0 {
		p.CandidatesPerOpen = round2(float64(p.TotalCandidates) / float64(p.TotalOpen))
	}
	for _, d := range depts {
		d.Open = d.Openings - d.Filled
		d.FillRatePct = pct(d.Filled, d.Openings)
		p.Departments = append(p.Departments, *d)
	}
	sort.SliceStable(p.Departments, func(i, j int) bool {
		if p.Departments[i].FillRatePct != p.Departments[j].FillRatePct {
			return p.Departments[i].FillRatePct < p.Departments[j].FillRatePct
		}
		return p.Departments[i].Department < p.Departments[j].Department
	})
	// Roles: most urgent first (largest days over target), then lowest fill rate.
	sort.SliceStable(p.Roles, func(i, j int) bool {
		if p.Roles[i].DaysDelta != p.Roles[j].DaysDelta {
			return p.Roles[i].DaysDelta > p.Roles[j].DaysDelta
		}
		return p.Roles[i].FillRatePct < p.Roles[j].FillRatePct
	})
	sort.SliceStable(p.Late, func(i, j int) bool { return p.Late[i].DaysDelta > p.Late[j].DaysDelta })
	return p, nil
}

// DemoRoles is fixed fictional data (reference date 2026-12-17), fully offline.
func DemoRoles() []Role {
	return []Role{
		{"Backend Engineer", "Engineering", 6, 4, 35, 41, 128},
		{"Product Designer", "Design", 3, 3, 30, 26, 74},
		{"Sales Representative", "Sales", 8, 5, 28, 24, 210},
		{"Data Analyst", "Data", 4, 1, 40, 58, 96},
		{"Support Specialist", "Support", 10, 7, 21, 19, 340},
		{"Engineering Manager", "Engineering", 2, 0, 50, 67, 45},
	}
}
