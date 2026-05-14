package storage

import (
	"encoding/json"
	"os"

	"example.com/student/expense-cli/internal/domain"
)

type Data struct {
	Expenses []domain.Expense `json:"expenses"`
	Budgets  []domain.Budget  `json:"budgets"`
}

func Load(path string) (Data, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Data{}, nil
		}
		return Data{}, err
	}
	var data Data
	err = json.Unmarshal(file, &data)
	return data, err
}

func Save(path string, data Data) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes, 0644)
}
