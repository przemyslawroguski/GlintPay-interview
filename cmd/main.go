package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"GlintPayInterview/internal/topspenders"
)

func main() {
	filePath := flag.String("file", "data/sample-transactions.csv", "path to transactions CSV file")
	month := flag.String("month", "", "target month in YYYY-MM format")
	limit := flag.Int("limit", 5, "number of top spenders to return")

	flag.Parse()

	if *month == "" {
		fmt.Fprintln(os.Stderr, "missing required argument: --month")
		os.Exit(1)
	}

	transactions, err := topspenders.ReadTransactionsFromFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read transactions: %v\n", err)
		os.Exit(1)
	}

	topSpenders, err := topspenders.FindTopSpenders(transactions, *month, *limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to find top spenders: %v\n", err)
		os.Exit(1)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(topSpenders); err != nil {
		fmt.Fprintf(os.Stderr, "failed to encode output: %v\n", err)
		os.Exit(1)
	}

	for _, topSpender := range topSpenders {
		fmt.Println(topSpender.Rank, topSpender)
	}
}
