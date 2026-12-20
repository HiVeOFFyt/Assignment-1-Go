# Decisions

## 1. Map for books, slice for transactions

In `library/library.go` books are kept in a `map[string]Book`, so `AddBook` and `BorrowBook` find a book by its ID directly, in O(1) on average. In `bank/bank.go` transactions are kept in a `[]Transaction`, because `Deposit` and `Withdraw` need to keep the order of operations, and two identical deposits are allowed. If I swapped them, finding a book by ID would mean looping over the slice, O(n), and `AddBook` would need the same loop to check for duplicates. A map of transactions would lose their order, and it would need an artificial unique key, because identical operations would overwrite each other.

## 2. A method that must have a pointer receiver

`Deposit` in `bank/bank.go` must have the pointer receiver `(a *BankAccount)`. I checked it by removing the `*` (the "Deposit loses its star" experiment below). The deposit finished without an error and `go vet` printed nothing, but `GetBalance()` still returned 0 and `Transactions` stayed empty. With a value receiver Go passes a copy of the struct, so the changes are made to the copy and are lost when the method returns.

## 3. How ListEmployees prints the right details

In `company/company.go` the map `c.employees` stores values of the interface type `Employee`, which has one method, `GetDetails() string`. `FullTimeEmployee` and `PartTimeEmployee` each implement `GetDetails()` in their own way. `ListEmployees` only calls `c.employees[id].GetDetails()`. The interface value remembers the concrete type inside it, so Go picks the right method at run time, and `ListEmployees` needs no type checks.

## 4. Change request: list available books in the order they were added

I would add a field `order []string` to the `Library` struct in `library/library.go`, because iterating over a map has no fixed order. `AddBook` would do `l.order = append(l.order, book.ID)` after the duplicate check. `ListAvailableBooks` would loop over `l.order` instead of the map, take each book from `l.books[id]` and add it to the result if `!book.IsBorrowed`. `NewLibrary` can stay the same, because `append` works on a nil slice. `BorrowBook` and `ReturnBook` do not change either: the map still gives fast access by ID.

## 5. Checkpoint

It was a self-check, without a partner. `go run .` and `go vet ./...` passed, and the Library, Shapes and Bank checks worked as required. The clearest name was `validateAmount`, the least clear was `p` in `Triangle.Area`. During the checkpoint I made `ListEmployees` sort employees by ID (commit `acc3d05`), because map order changes between runs. After it I corrected `README.md`, which still said that the order can change. The full record is below.

## Checkpoint – week 2 practice, 20.12.2026

Islam, SE-2502. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 3, ~ 1, ✗ 2), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Employees in order – 3/3 tests in 5:44.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                          |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | go vet ./... is empty                                                                                         |
| 2   | Library errors       | Passed | ID: B1 Title: ff Author: ff Book added     ID: B1 Title: ff Author: ff  Error: book with ID B1 already exists |
| 3   | Shapes 3-4-5         | Passed | Triangle area: 6.00 perimeter: 12.00                                                                          |
| 4   | Bank edge cases      | Passed | Amount: 100 Done, balance: 100.00 Amount: 150 Error: insufficient funds: balance is 100.00                    |

- The clearest name, and why: validateAmount in bank.go – immediately tells you it checks that a deposit or withdrawal amount is valid
- The least clear name, and why: p in Triangle.Area (shapes/shapes.go) – a single-letter variable name;

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                          | Req. | Topic              | Result | My prediction or written answer                                                                                                                                                                                                                                                               | Did what A1 asks |
| ----------------------------- | ---- | ------------------ | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| go vet                        | P2   | Packages and names | ✓      | Nothing cause code is clean. After fmt.Printf("%d\n", "x") will be error cause type is wrong                                                                                                                                                                                                  | yes              |
| The star that does not matter | L3   | Pointer receivers  | ~      | Exactly in Go nothing will be noticeacle/ Cause It will link exactly to the same table of books                                                                                                                                                                                               | yes              |
| 3-4-5                         | S2   | Interfaces         | ✓      | Triangle area: 6.00 perimeter: 12.00                                                                                                                                                                                                                                                          | –                |
| x = append(x, …)              | B5   | Slices and append  | ✗      | In bank/bank.go transactions are added in deposit and withdraw using a.Transactions = append(a.Transactions, Transaction{}). If I remove a.Transactions = so only append() remains go build fails with an error saying that the result of append is evaluated but not used.                   | yes              |
| One loop, four shapes         | S3   | Interfaces         | ✓      | Type name prints by using shapeName(shape) with switch shape.(type). If I add Square{Side: 5} to the slice. The program will print - Square area: 25.00 perimeter: 20.00.                                                                                                                     | yes              |
| Remove one star               | B2   | Pointer receivers  | ✗      | if I remove * from Deposit's receiver (func (a BankAccount). if I remove * from Deposit's receiver (func (a BankAccount). After depositing 50 and checking the balance with GetBalance(), the original account balance will still be 0 (unchanged) and no transaction will appear in history. | yes              |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                                                               | What I saw                                                                                                        | Result |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ------ |
| Wrong key              | l.books anyway holds ID so if we add two books with exact IDs but different names, name of existing book will be changed by new one                                                                                                                       | nothing. Cause either have string type. Moreover it is a logic error not syntax                                   | ✓      |
| Friendly overdraft     | in bank -> withdraw withdrawing up to 100 more than the current balance will succeed instead of returning an insufficient funds error. However in bank -> balance balance will be negative on 100 and withdrawal will be recorded in Transaction history. | run will be succeed and balance will show -50. go vet also won't show anything                                    | ✓      |
| Deposit loses its star | in bank -> deposit operation will be as usual. But in bank -> balance balance won't change. bank -> transaction history new transaction will not be added                                                                                                 | go run depositing money succeeded without error. balance stay 0 and transaction remai empty. go vet print nothing | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                      | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transaction type []Trancaction                 | ✓      |
| The exact error message when you borrow a book that does not exist.            | book with ID ... not found                     | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit Withdraw RunMenu GetBalance            | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | through function shapeName(shape Shape) string | ✓      |
| Key type and value type of the map in Company.                                 | uint64  and value Employee                     | ✓      |

### To revise before the Defence Quiz

- Slices and append – Lecture 1: append returns the new slice – always assign it.
- Pointer receivers – Lecture 2: value receiver = copy, pointer receiver = the original.

### What I changed after the checkpoint

See answer 5: `ListEmployees` now sorts by ID (commit `acc3d05`), and `README.md` describes the new order.
