package domain

import "testing"

func TestSummaryByCategory(t *testing.T) {
	tests := []struct {
		name     string
		expenses []Expense
		want     map[string]int
	}{
		{
			name: "Simple grouping",
			expenses: []Expense{
				{Amount: 100, Category: "Food"},
				{Amount: 200, Category: "Food"},
				{Amount: 50, Category: "Other"},
			},
			want: map[string]int{"Food": 300, "Other": 50},
		},
		{
			name:     "Empty list",
			expenses: []Expense{},
			want:     map[string]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateTotals(tt.expenses)
			if len(got) != len(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Errorf("for %s: got %d, want %d", k, got[k], v)
				}
			}
		})
	}
}
