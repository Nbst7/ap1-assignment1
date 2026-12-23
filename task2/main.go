package main

import (
	"fmt"
	"strings"
)

const MinYear, MaxYear = 1450, 2026

type Publisher struct {
	Name, City string
}

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Pages     int
	Publisher Publisher
	Available bool
}

func NewBook(id int, title, author string, year, pages int, pub Publisher) (Book, error) {
	if id <= 0 {
		return Book{}, fmt.Errorf("id must be positive, got %d", id)
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return Book{}, fmt.Errorf("title must not be empty")
	}
	author = strings.TrimSpace(author)
	if author == "" {
		return Book{}, fmt.Errorf("author must not be empty")
	}
	if year < MinYear || year > MaxYear {
		return Book{}, fmt.Errorf("year %d out of range %d-%d", year, MinYear, MaxYear)
	}
	if pages <= 0 {
		return Book{}, fmt.Errorf("pages must be positive, got %d", pages)
	}
	return Book{ID: id, Title: title, Author: author, Year: year, Pages: pages, Publisher: pub, Available: true}, nil
}

func Borrow(b *Book) error {
	if !b.Available {
		return fmt.Errorf("book %d (%q) is already borrowed", b.ID, b.Title)
	}
	b.Available = false
	return nil
}

func Return(b *Book) error {
	if b.Available {
		return fmt.Errorf("book %d (%q) is not borrowed", b.ID, b.Title)
	}
	b.Available = true
	return nil
}

func Describe(b Book) string {
	state := "borrowed"
	if b.Available {
		state = "available"
	}
	return fmt.Sprintf("#%d %s by %s (%d, %s, %s), %d pages, %s", b.ID, b.Title, b.Author, b.Year, b.Publisher.Name, b.Publisher.City, b.Pages, state)
}

func main() {
	book, err := NewBook(1, " The Gopher’s Handbook ", "A. Gopher", 2026, 352, Publisher{Name: "Steppe Press", City: "Astana"})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(Describe(book))

	_, err = NewBook(2, "   ", "A. Gopher", 2020, 100, Publisher{})
	fmt.Println("error:", err)
	_, err = NewBook(2, "Valid title", "A. Gopher", 1200, 100, Publisher{})
	fmt.Println("error:", err)
	_, err = NewBook(0, "Valid title", "A. Gopher", 2020, 100, Publisher{})
	fmt.Println("error:", err)

	fmt.Println("borrow:", Borrow(&book))
	fmt.Println("borrow:", Borrow(&book))
	fmt.Println(Describe(book))
	fmt.Println("return:", Return(&book))
	fmt.Println("return:", Return(&book))

	copyBook := book
	copyBook.Title = "A Changed Copy"
	copyBook.Publisher.City = "Almaty"
	fmt.Printf("original: %s / %s\n", book.Title, book.Publisher.City)
	fmt.Printf("copy: %s / %s\n", copyBook.Title, copyBook.Publisher.City)
	fmt.Printf("equal after copy? %t\n", book == copyBook)
}
