package domain

import "sort"

func CalculateTotals(expenses []Expense) map[string]int {
	totals := make(map[string]int)
	for _, e := range expenses {
		totals[e.Category] += e.Amount
	}
	return totals
}

func GenerateReport(period string, expenses []Expense, budgets []Budget) Report {
	totals := CalculateTotals(expenses)
	var warnings []string
	for _, b := range budgets {
		if b.Month == period {
			if sum, ok := totals[b.Category]; ok && sum > b.Limit {
				warnings = append(warnings, "Limit exceeded for "+b.Category)
			}
		}
	}
	return Report{
		Period:   period,
		Totals:   totals,
		Warnings: warnings,
	}
}

func SortExpenses(expenses []Expense) {
	sort.Slice(expenses, func(i, j int) bool {
		return expenses[i].Date.Before(expenses[j].Date)
	})
}
