package main

import "testing"

func TestDemoBasketRespectsBudgetAndTote(t *testing.T) {
	res, err := planMarket(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalCost > 120 || res.TotalKg > 12 {
		t.Fatalf("over limits: cost=%v kg=%v", res.TotalCost, res.TotalKg)
	}
	if res.ItemsCount < 5 || res.StallsVisited < 3 {
		t.Fatalf("thin basket: %+v", res)
	}
	if res.BudgetLeft != round2(120-res.TotalCost) {
		t.Fatalf("budget_left mismatch: %+v", res)
	}
}

func TestSeasonFiltering(t *testing.T) {
	winter, err := planMarket(MarketInput{Budget: 500, People: 2, Meals: 4, Season: "winter", ToteCapacityKg: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"tomatoes", "corn"} {
		if contains(winter.Basket, banned) {
			t.Fatalf("winter basket has %s: %s", banned, winter.Basket)
		}
	}
	if !contains(winter.Basket, "oranges") {
		t.Fatalf("winter basket should have oranges: %s", winter.Basket)
	}
}

func TestScalingAndValidation(t *testing.T) {
	big, err := planMarket(MarketInput{Budget: 500, People: 6, Meals: 7, Season: "summer", ToteCapacityKg: 60})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(big.Basket, "x3") {
		t.Fatalf("expected x3 units for 42 servings-meals: %s", big.Basket)
	}
	for _, bad := range []MarketInput{
		{Budget: 0, People: 2, Meals: 4, Season: "summer", ToteCapacityKg: 12},
		{Budget: 50, People: 0, Meals: 4, Season: "summer", ToteCapacityKg: 12},
		{Budget: 50, People: 2, Meals: 4, Season: "monsoon", ToteCapacityKg: 12},
		{Budget: 50, People: 2, Meals: 4, Season: "summer", ToteCapacityKg: 0},
	} {
		if _, err := planMarket(bad); err == nil {
			t.Fatalf("expected error for %+v", bad)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
