package cli

import (
	"example.com/student/expense-cli/internal/domain"
	"example.com/student/expense-cli/internal/storage"
	"fmt"
	"time"
)

func Add(path string, amount int, category, note, dateStr string) {
	if amount <= 0 {
		fmt.Println("Error: amount must be positive")
		return
	}
	data, _ := storage.Load(path)
	date, err := time.Parse("2006-01-02", dateStr)
	if dateStr != "" && err != nil {
		fmt.Println("Error: invalid date format (expected YYYY-MM-DD)")
		return
	}
	if dateStr == "" {
		date = time.Now()
	}
	data.Expenses = append(data.Expenses, domain.Expense{
		Date:     date,
		Amount:   amount,
		Category: category,
		Note:     note,
	})
	storage.Save(path, data)
	fmt.Println("Added")
}

func List(path string, month int, category string) {
	data, _ := storage.Load(path)
	var filtered []domain.Expense
	for _, e := range data.Expenses {
		if (month == 0 || int(e.Date.Month()) == month) && (category == "" || e.Category == category) {
			filtered = append(filtered, e)
		}
	}
	domain.SortExpenses(filtered)
	for _, e := range filtered {
		fmt.Printf("%s | %d | %s | %s\n", e.Date.Format("2006-01-02"), e.Amount, e.Category, e.Note)
	}
}

func Summary(path string, month int) {
	data, _ := storage.Load(path)
	var filtered []domain.Expense
	monthStr := fmt.Sprintf("%d", month)
	for _, e := range data.Expenses {
		if month == 0 || int(e.Date.Month()) == month {
			filtered = append(filtered, e)
		}
	}
	report := domain.GenerateReport(monthStr, filtered, data.Budgets)
	for cat, sum := range report.Totals {
		fmt.Printf("%s: %d\n", cat, sum)
	}
	for _, w := range report.Warnings {
		fmt.Println("Warning:", w)
	}
}

func Budget(path string, month int, category string, limit int) {
	data, _ := storage.Load(path)
	monthStr := fmt.Sprintf("%d", month)
	found := false
	for i, b := range data.Budgets {
		if b.Month == monthStr && b.Category == category {
			data.Budgets[i].Limit = limit
			found = true
			break
		}
	}
	if !found {
		data.Budgets = append(data.Budgets, domain.Budget{Month: monthStr, Category: category, Limit: limit})
	}
	storage.Save(path, data)
	fmt.Println("Budget set")
}
