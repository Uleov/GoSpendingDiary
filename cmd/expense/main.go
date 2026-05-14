package main

import (
	"example.com/student/expense-cli/internal/cli"
	"flag"
	"os"
)

const dataFile = "data/expenses.json"

func main() {
	if len(os.Args) < 2 {
		return
	}

	switch os.Args[1] {
	case "add":
		cmd := flag.NewFlagSet("add", flag.ExitOnError)
		amount := cmd.Int("amount", 0, "")
		category := cmd.String("category", "Other", "")
		note := cmd.String("note", "", "")
		date := cmd.String("date", "", "")
		cmd.Parse(os.Args[2:])
		cli.Add(dataFile, *amount, *category, *note, *date)

	case "list":
		cmd := flag.NewFlagSet("list", flag.ExitOnError)
		month := cmd.Int("month", 0, "")
		category := cmd.String("category", "", "")
		cmd.Parse(os.Args[2:])
		cli.List(dataFile, *month, *category)

	case "summary":
		cmd := flag.NewFlagSet("summary", flag.ExitOnError)
		month := cmd.Int("month", 0, "")
		cmd.Parse(os.Args[2:])
		cli.Summary(dataFile, *month)

	case "budget":
		cmd := flag.NewFlagSet("budget", flag.ExitOnError)
		month := cmd.Int("month", 0, "")
		category := cmd.String("category", "", "")
		limit := cmd.Int("limit", 0, "")
		cmd.Parse(os.Args[2:])
		cli.Budget(dataFile, *month, *category, *limit)
	}
}
