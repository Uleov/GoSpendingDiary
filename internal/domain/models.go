package domain

import "time"

type Expense struct {
	Date     time.Time
	Amount   int
	Category string
	Note     string
}

type Budget struct {
	Month    string
	Category string
	Limit    int
}

type Report struct {
	Period   string
	Totals   map[string]int
	Warnings []string
}
