package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Farmers market trip planner: seasonal stall catalog, greedy basket that
// respects budget and tote capacity, stalls ordered into a walking route.
type marketItem struct {
	name     string
	stall    string
	price    float64 // per unit, demo currency
	kg       float64 // per unit
	seasons  string  // comma list, or "all"
	priority int     // higher = more useful per meal
}

var stallOrder = []string{"produce", "orchard", "bakery", "dairy & eggs", "pantry"}

var marketCatalog = []marketItem{
	{"leafy greens", "produce", 5, 0.5, "all", 95},
	{"tomatoes", "produce", 6, 1.0, "summer,autumn", 92},
	{"carrots", "produce", 4, 1.0, "all", 88},
	{"herbs bunch", "produce", 3, 0.2, "all", 80},
	{"corn", "produce", 5, 1.2, "summer", 78},
	{"mushrooms", "produce", 14, 0.4, "spring,autumn", 70},
	{"apples", "orchard", 7, 1.0, "autumn,winter", 76},
	{"oranges", "orchard", 6, 1.2, "winter,spring", 74},
	{"sourdough loaf", "bakery", 12, 0.8, "all", 90},
	{"eggs (dozen)", "dairy & eggs", 9, 0.7, "all", 94},
	{"farm cheese", "dairy & eggs", 18, 0.5, "all", 68},
	{"dry beans", "pantry", 8, 1.0, "all", 86},
	{"honey jar", "pantry", 22, 0.5, "all", 55},
	{"jam jar", "pantry", 15, 0.4, "all", 52},
	{"coffee beans", "pantry", 28, 0.5, "all", 48},
}

type MarketInput struct {
	Budget         float64 `json:"budget"`
	People         float64 `json:"people"`
	Meals          float64 `json:"meals"`
	Season         string  `json:"season"`
	ToteCapacityKg float64 `json:"tote_capacity_kg"`
}

type MarketResult struct {
	Season        string   `json:"season"`
	TotalCost     float64  `json:"total_cost"`
	BudgetLeft    float64  `json:"budget_left"`
	TotalKg       float64  `json:"total_kg"`
	ItemsCount    int      `json:"items_count"`
	StallsVisited int      `json:"stalls_visited"`
	CostPerMeal   float64  `json:"cost_per_meal"`
	Route         string   `json:"route"`
	Basket        string   `json:"basket"`
	Warnings      []string `json:"warnings"`
}

func demoInput() MarketInput {
	return MarketInput{Budget: 120, People: 2, Meals: 4, Season: "summer", ToteCapacityKg: 12}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func inSeason(it marketItem, season string) bool {
	if it.seasons == "all" {
		return true
	}
	for _, s := range strings.Split(it.seasons, ",") {
		if s == season {
			return true
		}
	}
	return false
}

func planMarket(in MarketInput) (MarketResult, error) {
	switch in.Season {
	case "spring", "summer", "autumn", "winter":
	default:
		return MarketResult{}, fmt.Errorf("unknown season: %s", in.Season)
	}
	if in.Budget <= 0 || in.Budget > 100000 {
		return MarketResult{}, fmt.Errorf("budget must be in (0, 100000]")
	}
	if in.People < 1 || in.People > 50 {
		return MarketResult{}, fmt.Errorf("people must be in [1, 50]")
	}
	if in.Meals < 1 || in.Meals > 60 {
		return MarketResult{}, fmt.Errorf("meals must be in [1, 60]")
	}
	if in.ToteCapacityKg <= 0 || in.ToteCapacityKg > 100 {
		return MarketResult{}, fmt.Errorf("tote_capacity_kg must be in (0, 100]")
	}
	// Units per item scale with servings-meals covered.
	units := 1.0
	switch servings := in.People * in.Meals; {
	case servings > 20:
		units = 3
	case servings > 8:
		units = 2
	}
	candidates := []marketItem{}
	skipped := 0
	for _, it := range marketCatalog {
		if inSeason(it, in.Season) {
			candidates = append(candidates, it)
		} else {
			skipped++
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].priority > candidates[j].priority
	})
	total, kg := 0.0, 0.0
	basket := []string{}
	stallsSeen := map[string]bool{}
	cooler := false
	for _, it := range candidates {
		cost, weight := it.price*units, it.kg*units
		if total+cost > in.Budget || kg+weight > in.ToteCapacityKg {
			continue
		}
		total += cost
		kg += weight
		label := it.name
		if units > 1 {
			label = fmt.Sprintf("%s x%d", it.name, int(units))
		}
		basket = append(basket, label)
		stallsSeen[it.stall] = true
		if it.stall == "dairy & eggs" {
			cooler = true
		}
	}
	route := []string{}
	for _, s := range stallOrder {
		if stallsSeen[s] {
			route = append(route, s)
		}
	}
	warnings := []string{}
	if in.Budget-total < in.Budget*0.1 {
		warnings = append(warnings, "tight_budget")
	}
	if kg > in.ToteCapacityKg*0.9 {
		warnings = append(warnings, "tote_full")
	}
	if cooler {
		warnings = append(warnings, "bring_cooler")
	}
	if skipped >= 3 {
		warnings = append(warnings, "seasonal_gaps")
	}
	return MarketResult{
		Season: in.Season, TotalCost: round2(total),
		BudgetLeft: round2(in.Budget - total), TotalKg: round1(kg),
		ItemsCount: len(basket), StallsVisited: len(route),
		CostPerMeal: round2(total / in.Meals),
		Route:       strings.Join(route, " -> "),
		Basket:      strings.Join(basket, ", "),
		Warnings:    warnings,
	}, nil
}
