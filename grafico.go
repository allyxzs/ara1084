package main

import "fmt"

// ChartSVG is deterministic: energy intensity per demo scenario.
func ChartSVG() string {
	sum, _ := SimulateAll(DemoScenarios())
	s := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"400\" viewBox=\"0 0 760 400\">\n" +
		"<rect width=\"760\" height=\"400\" fill=\"#100d1c\"/>\n" +
		"<text x=\"36\" y=\"44\" fill=\"#f3f0ff\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\">ARA 1084 — estimated energy (kWh/m²·year)</text>\n"
	cols := []string{"#8b7bff", "#a78bfa", "#c4b5fd", "#7dd3fc"}
	for i, r := range sum.Results {
		y := 84 + i*74
		w := r.EnergyKWhM2 * 3.2
		if w > 430 {
			w = 430
		}
		s += fmt.Sprintf("<text x=\"36\" y=\"%d\" fill=\"#ddd6fe\" font-family=\"sans-serif\" font-size=\"16\">%s</text>\n", y+22, r.Name)
		s += fmt.Sprintf("<rect x=\"270\" y=\"%d\" width=\"430\" height=\"30\" rx=\"15\" fill=\"#ffffff\" opacity=\"0.12\"/>\n", y)
		s += fmt.Sprintf("<rect x=\"270\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"15\" fill=\"%s\"/>\n", y, w, cols[i%len(cols)])
		s += fmt.Sprintf("<text x=\"706\" y=\"%d\" fill=\"#f3f0ff\" font-family=\"sans-serif\" font-size=\"16\" font-weight=\"bold\">%.0f</text>\n", y+22, r.EnergyKWhM2)
	}
	return s + "</svg>\n"
}
