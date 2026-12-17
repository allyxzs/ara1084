package main

import (
	"fmt"
	"math"
	"sort"
)

// Scenario is one building experiment: envelope + use parameters.
type Scenario struct {
	Name       string  `json:"name"`
	AreaM2     float64 `json:"area_m2"`
	Insulation float64 `json:"insulation"` // 0..10
	Shading    float64 `json:"shading"`    // 0..100 %
	Occupancy  float64 `json:"occupancy"`  // people
	ClimateC   float64 `json:"climate_c"`  // mean outdoor temperature
}

type Result struct {
	Name        string  `json:"name"`
	EnergyKWhM2 float64 `json:"energy_kwh_m2_year"`
	TotalKWh    float64 `json:"total_kwh_year"`
	ComfortPct  float64 `json:"comfort_pct"`
	CO2KgYear   float64 `json:"co2_kg_year"`
	Grade       string  `json:"grade"`
}

type Summary struct {
	Results     []Result `json:"results"`
	Best        string   `json:"best"`
	BaselineKWh float64  `json:"baseline_kwh_m2_year"`
	SavingPct   float64  `json:"saving_pct_vs_worst"`
}

// Simulate estimates annual energy intensity and thermal comfort.
// Transparent toy model: base load grows with climate stress and occupancy
// density; insulation and shading cut it with diminishing returns.
func Simulate(s Scenario) (Result, error) {
	if s.AreaM2 <= 0 {
		return Result{}, fmt.Errorf("area_m2 must be positive for %s", s.Name)
	}
	if s.Insulation < 0 || s.Insulation > 10 {
		return Result{}, fmt.Errorf("insulation out of 0-10 for %s", s.Name)
	}
	if s.Shading < 0 || s.Shading > 100 {
		return Result{}, fmt.Errorf("shading out of 0-100 for %s", s.Name)
	}
	if s.Occupancy < 0 {
		return Result{}, fmt.Errorf("occupancy must be >= 0 for %s", s.Name)
	}
	climateStress := math.Abs(s.ClimateC-21) / 10 // 0 at 21C
	density := s.Occupancy / s.AreaM2            // people per m2
	base := 95 + 55*climateStress + 90*math.Min(density, 0.3)
	insFactor := 1 - 0.45*(1-math.Exp(-s.Insulation/3.5))
	shadeFactor := 1 - 0.28*(s.Shading/100)
	energy := base * insFactor * shadeFactor
	comfort := 52 + 4.2*s.Insulation + 0.22*s.Shading - 26*climateStress - 40*math.Min(density, 0.3)
	comfort = math.Max(5, math.Min(98, comfort))
	grade := "D"
	switch {
	case energy < 70:
		grade = "A"
	case energy < 95:
		grade = "B"
	case energy < 125:
		grade = "C"
	}
	return Result{
		Name: s.Name, EnergyKWhM2: round2(energy),
		TotalKWh: round2(energy * s.AreaM2), ComfortPct: round2(comfort),
		CO2KgYear: round2(energy * s.AreaM2 * 0.09), Grade: grade,
	}, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func SimulateAll(list []Scenario) (Summary, error) {
	if len(list) == 0 {
		return Summary{}, fmt.Errorf("no scenarios")
	}
	results := make([]Result, 0, len(list))
	for _, s := range list {
		r, err := Simulate(s)
		if err != nil {
			return Summary{}, err
		}
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool { return results[i].EnergyKWhM2 < results[j].EnergyKWhM2 })
	worst := results[len(results)-1].EnergyKWhM2
	saving := 0.0
	if worst > 0 {
		saving = round2((worst - results[0].EnergyKWhM2) / worst * 100)
	}
	return Summary{Results: results, Best: results[0].Name, BaselineKWh: worst, SavingPct: saving}, nil
}

func DemoScenarios() []Scenario {
	return []Scenario{
		{Name: "Baseline 1990s", AreaM2: 2400, Insulation: 2, Shading: 10, Occupancy: 180, ClimateC: 27},
		{Name: "Insulation retrofit", AreaM2: 2400, Insulation: 8, Shading: 10, Occupancy: 180, ClimateC: 27},
		{Name: "Shading + insulation", AreaM2: 2400, Insulation: 8, Shading: 70, Occupancy: 180, ClimateC: 27},
		{Name: "Dense office, mild climate", AreaM2: 1200, Insulation: 6, Shading: 40, Occupancy: 300, ClimateC: 22},
	}
}
