package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/HiVeOFFyt/assignment1/bank"
	"github.com/HiVeOFFyt/assignment1/company"
	"github.com/HiVeOFFyt/assignment1/library"
	"github.com/HiVeOFFyt/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := bank.NewBankAccount("KZ001", "Islam")

	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			return
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			lib.RunMenu(scanner)
		case "2":
			fmt.Println("\n--- Shapes ---")
			shapes.PrintShapes()
		case "3":
			company.RunDemo()
		case "4":
			account.RunMenu(scanner)
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
