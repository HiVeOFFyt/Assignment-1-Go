package library

import (
	"bufio"
	"fmt"
	"strings"
)

func (l *Library) RunMenu(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Library ---")
		fmt.Println("1. Add")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("5. Back")

		choice, ok := readLine(scanner, "Choose an option: ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			id, _ := readLine(scanner, "ID: ")
			title, _ := readLine(scanner, "Title: ")
			author, ok := readLine(scanner, "Author: ")
			if !ok {
				return
			}
			if id == "" {
				fmt.Println("Error: ID cannot be empty")
				continue
			}
			book := Book{ID: id, Title: title, Author: author}
			if err := l.AddBook(book); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Book added")
		case "2":
			id, ok := readLine(scanner, "ID: ")
			if !ok {
				return
			}
			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Book borrowed")
		case "3":
			id, ok := readLine(scanner, "ID: ")
			if !ok {
				return
			}
			if err := l.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Book returned")
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
				continue
			}
			for _, book := range books {
				fmt.Printf("%s: %s by %s\n", book.ID, book.Title, book.Author)
			}
		case "5":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

// readLine prints the prompt and reads one line; ok is false when input ends.
func readLine(scanner *bufio.Scanner, prompt string) (line string, ok bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}
