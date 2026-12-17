package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders fill-rate bars per role, colored by status against the
// time-to-hire target, with avg vs target days. Deterministic byte-for-byte.
func ChartSVG(roles []Role) string {
	p, err := BuildPanel(roles)
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 120\"></svg>\n"
	}
	rs := append([]RoleReport(nil), p.Roles...)
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].FillRatePct > rs[j].FillRatePct })
	colors := map[string]string{"complete": "#2dd4bf", "ontrack": "#5eead4", "late": "#fbbf24", "critical": "#fb7185"}
	h := 130 + len(rs)*58
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Fill rate by role">`+"\n", h))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#04151a"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e6fff9">ARA 1272 — Fill rate by role (%%)</text>`+"\n", h))
	b.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="monospace" font-size="15" fill="#7dd8c8">overall %.2f%% filled · avg %.2fd vs target %.2fd · %d late roles</text>`+"\n",
		p.FillRatePct, p.AvgDays, p.TargetDays, p.LateRoles))
	// goal line at 100% -> x 300..700
	b.WriteString(fmt.Sprintf(`<line x1="700" y1="92" x2="700" y2="%d" stroke="#2dd4bf" stroke-dasharray="5 5" opacity="0.7"/><text x="664" y="%d" font-family="monospace" font-size="13" fill="#5eead4">goal 100%%</text>`+"\n", h-24, h-8))
	for i, r := range rs {
		y := 104 + i*58
		w := r.FillRatePct / 100 * 400
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#c9f5ec">%s</text>`, y+22, r.Title))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="400" height="30" rx="9" fill="#ffffff" opacity="0.08"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="30" rx="9" fill="%s"/>`, y, w, colors[r.Status]))
		b.WriteString(fmt.Sprintf(`<text x="712" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%d/%d · %.0fd/%0.0fd</text>`+"\n",
			y+22, r.Filled, r.Openings, r.AvgDays, r.TargetDays))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
