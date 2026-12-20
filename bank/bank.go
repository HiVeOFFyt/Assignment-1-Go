package bank

import (
	"errors"
	"fmt"
	"math"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{AccountNumber: accountNumber, HolderName: holderName}
}

func (a *BankAccount) Deposit(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

// validateAmount also rejects NaN and Inf, which strconv.ParseFloat accepts as input.
func validateAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be a finite number")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}
