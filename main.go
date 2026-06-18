package main

import (
	"GlintPayInterview/internal/topspenders"
	"fmt"
)

func main() {
	transactions, err := topspenders.ReadTransactionsFromFile("data/sample-transactions.csv")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	topSpenders, err := topspenders.FindTopSpenders(transactions, "2020-05", 5)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	for _, topSpender := range topSpenders {
		fmt.Println(topSpender.Rank, topSpender)
	}
}
