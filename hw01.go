package main

import (
	"errors"
	"fmt"
)

type Book struct {
	Title  string
	Author string
	ISBN   string
	Copies int
}

type Reader struct {
	ID   string
	Name string
}

type Library struct {
	Books   map[string]*Book
	Readers map[string]*Reader
}

func NewBook(title string, author string, isbn string, copies int) *Book {
	return &Book{
		Title:  title,
		Author: author,
		ISBN:   isbn,
		Copies: copies,
	}
}

func NewLibrary() *Library {
	return &Library{
		Books:   make(map[string]*Book),
		Readers: make(map[string]*Reader),
	}
}

func (lib *Library) AddBook(book *Book) {
	lib.Books[book.ISBN] = book
	fmt.Printf("Book %s has added in Library\n", book.Title)
}

func (lib *Library) RemoveBook(isbn string) error {
	if _, exists := lib.Books[isbn]; !exists {
		return errors.New("cant find book")
	}
	delete(lib.Books, isbn)
	fmt.Printf("Book with isbn %s was deleted from Library\n", isbn)
	return nil
}

func (lib *Library) RegisterReader(reader *Reader) {
	lib.Readers[reader.ID] = reader
	fmt.Printf("New reader %s has been registered\n", reader.Name)
}

func (lib *Library) RemoveReader(id string) error {
	if _, exists := lib.Readers[id]; !exists {
		return errors.New("cant find reader")
	}
	delete(lib.Readers, id)
	fmt.Printf("Reader with id %s was deleted from Library", id)
	return nil
}

func (lib *Library) IssueBook(isbn, readerID string) error {
	book, bookExists := lib.Books[isbn]
	if !bookExists {
		return errors.New("book has not found")
	}

	reader, readerExists := lib.Readers[readerID]
	if !readerExists {
		return errors.New("reader has not registered")
	}

	if book.Copies <= 0 {
		return errors.New("book enought")
	}

	book.Copies--
	fmt.Printf("Book '%s' has been issued to the reader. '%s'. Copies remaining: %d\n",
		book.Title, reader.Name, book.Copies)
	return nil
}

func (lib *Library) ReturnBook(isbn string) error {
	book, exists := lib.Books[isbn]
	if !exists {
		return errors.New("book cant found in library")
	}

	book.Copies++
	fmt.Printf("book'%s' was return: %d\n", book.Title, book.Copies)
	return nil
}

func (lib *Library) PrintBooks() {
	fmt.Println("\nList book in library:")
	for _, book := range lib.Books {
		fmt.Printf("  Name: %s | authro: %s | ISBN: %s | Copies: %d\n",
			book.Title, book.Author, book.ISBN, book.Copies)
	}
}

func (lib *Library) PrintReaders() {
	fmt.Println("\nList of readers:")
	for _, reader := range lib.Readers {
		fmt.Printf("  Name: %s | ID: %s\n", reader.Name, reader.ID)
	}
}

func main() {
	lib := NewLibrary()

	book1 := NewBook("Master and Margarita", "Michail Bulgakov", "978-5-17-071234-5", 5)
	book2 := NewBook("Harry Potter and philosophy rock", "Dj. K. Rouling", "978-0-7475-3269-9", 4)
	book3 := NewBook("Hitchhiking through the galaxy", "Duglas Adam", "978-5-17-098748-1", 6)
	book4 := NewBook("1984", "George Orwell", "978-1-44-343497-3", 3)

	lib.AddBook(book1)
	lib.AddBook(book2)
	lib.AddBook(book3)
	lib.AddBook(book4)

	reader1 := &Reader{Name: "Serkebayev Madiyar", ID: "R-0001"}
	reader2 := &Reader{Name: "Zhenis Aitbayev", ID: "R-0002"}

	lib.RegisterReader(reader1)
	lib.RegisterReader(reader2)

	lib.PrintBooks()
	lib.PrintReaders()



	fmt.Println("\n--- Give  ---")
	err := lib.IssueBook("978-1-44-343497-3", "R-0001")
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = lib.IssueBook("978-5-17-071234-5", "R-0002")
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = lib.IssueBook("978-0-7475-3269-9", "R-0001")
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = lib.IssueBook("random-isbn-for-error", "R-0001")
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = lib.IssueBook("978-5-17-071234-5", "R-9999")
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = lib.IssueBook("978-1-44-343497-3", "R-0001")
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = lib.IssueBook("978-1-44-343497-3", "R-0001")
	if err != nil {
		fmt.Println("Error:", err)
	}



	fmt.Println("\n--- Return ---")
	err = lib.ReturnBook("978-5-17-071234-5")
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n--- Remove ---")
	err = lib.RemoveBook("978-1-44-343497-3")
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n--- Remove ---")
	err = lib.RemoveReader("R002")
	if err != nil {
		fmt.Println("Error:", err)
	}

	lib.PrintBooks()
	lib.PrintReaders()
}
