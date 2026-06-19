# Top spenders

## Introduction
We want to identify the top spenders for a given month, so we run cohort analysis on this subset of clients.

### Definitions:
· Spender: A user who is spending money with their card
· GGM stands for cost of gold / g (vs XAU which is gold price per ounce)

### Data
Dummy data attached, covering various types of transactions.

## Assessment
* Create a skeleton service
* Ability to run the code from the command line and assess output

### Acceptance Criteria
- Top 5 spenders
- Output format must provide information relevant for setting up a marketing campaign (emails sent out to those users) and run further data analysis on those client, using additional sources of data.

## How to run

Run the application from the project root:

```bash
go run ./cmd/main.go --file data/sample-transactions.csv --month 2020-02 --limit 5
```

### Parameters

| Parameter | Description                          | Example                        |
| --------- | ------------------------------------ | ------------------------------ |
| `--file`  | Path to the transaction CSV file     | `data/sample-transactions.csv` |
| `--month` | Month to analyse in `YYYY-MM` format | `2020-02`                      |
| `--limit` | Number of top spenders to return     | `5`                            |
