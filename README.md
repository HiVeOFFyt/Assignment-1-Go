# Assignment 1 – Go Basics

One Go module with four packages: `library`, `shapes`, `company` and `bank`.
`main.go` shows the top-level menu.

## How to run

Go 1.22 or newer is required. From the project folder:

```
go run .
```

Choose an exercise by its number; `0` goes back or exits. Data is kept in memory until the program exits.

```
=== Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an option:
```

The menus are printed again after every action. They are left out of the samples below.

## Sample sessions

### 1. Library

```
Choose an option: 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added
Choose an option: 2
ID: B7
Error: book with ID B7 not found
Choose an option: 2
ID: B1
Book borrowed
Choose an option: 4
No available books
Choose an option: 3
ID: B1
Book returned
Choose an option: 4
B1: The Go Programming Language by Donovan
Choose an option: 0
```

### 2. Shapes

```
--- Shapes ---
Rectangle area: 12.00 perimeter: 14.00
Circle area: 28.27 perimeter: 18.85
Square area: 16.00 perimeter: 16.00
Triangle area: 6.00 perimeter: 12.00
```

### 3. Company

The demo tries to add a third employee with an ID that is already taken.
The order of employees can change between runs because they are stored in a map.

```
--- Company ---
Error: employee with ID 1 already exists
Full-time #1 Alice, salary: 500000.00 per month
Part-time #2 Bob, rate: 2500.00 per hour, hours: 40.0, pay: 100000.00
```

### 4. Bank

```
--- Bank: account KZ001, Islam ---
Choose an option: 1
Amount: 0
Error: amount must be greater than 0
Choose an option: 1
Amount: 100.50
Done, balance: 100.50
Choose an option: 2
Amount: 500
Error: insufficient funds: balance is 100.50
Choose an option: 2
Amount: 40
Done, balance: 60.50
Choose an option: 3
Balance: 60.50
Choose an option: 4
1. Deposit: 100.50
2. Withdrawal: 40.00
Choose an option: 0
```
