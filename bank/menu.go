package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func (a *BankAccount) RunMenu(scanner *bufio.Scanner) {
	for {
		fmt.Printf("\n--- Bank: account %s, %s ---\n", a.AccountNumber, a.HolderName)
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		choice, ok := readLine(scanner, "Choose an option: ")
		if !ok {
			return
		}

		switch choice {
		case "1", "2":
			text, ok := readLine(scanner, "Amount: ")
			if !ok {
				return
			}
			amount, err := strconv.ParseFloat(text, 64)
			if err != nil {
				fmt.Println("Error: amount must be a number")
				continue
			}
			if choice == "1" {
				err = a.Deposit(amount)
			} else {
				err = a.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Printf("Done, balance: %.2f\n", a.GetBalance())
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			if len(a.Transactions) == 0 {
				fmt.Println("No transactions yet")
				continue
			}
			for i, transaction := range a.Transactions {
				fmt.Printf("%d. %s: %.2f\n", i+1, transaction.Type, transaction.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func readLine(scanner *bufio.Scanner, prompt string) (line string, ok bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}
