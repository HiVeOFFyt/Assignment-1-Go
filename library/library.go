package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(book Book) error {
	if _, exists := l.books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}
	l.books[book.ID] = book
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book with ID %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book with ID %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book with ID %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book with ID %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := []Book{}
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
