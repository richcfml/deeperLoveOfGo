package books

import (
	"fmt"
)

type Book struct {
	Title  string
	Author string
	Copies int
}

func BookToString(book Book) string {
	return fmt.Sprintf("%v by %v (%v copies)", book.Title, book.Author, book.Copies)
}

func GetAllBooks() []Book {

	return []Book{
		{
			Title:  "Sea Room",
			Author: "Adam Nicolson",
			Copies: 2,
		},
		{
			Title:  "The Sea Around Us",
			Author: "Rachel Carson",
			Copies: 1,
		},
	}
}
