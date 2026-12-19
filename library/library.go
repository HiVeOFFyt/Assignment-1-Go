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
