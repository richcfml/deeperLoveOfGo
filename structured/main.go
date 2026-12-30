package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Copies int
}

func main() {
	//fmt.Println("Books in stock:")
	//book := Book{
	//	Title:  "Sea Room",
	//	Author: "Adam Nicolson",
	//	Copies: 2,
	//}

	//printBook(book)

	TestBookToString_FormatsBookInfoAsString()
	fmt.Println("It's all good!")
}

func printBook(book Book) {

	fmt.Printf("%v by %v - %v copies\n", book.Title, book.Author, book.Copies)

	fmt.Println(book.Title, "by", book.Author, "-", book.Copies, "copies")
}

func BookToString(book Book) string {
	return fmt.Sprintf("%v by %v - %v copies", book.Title, book.Author, book.Copies)
}

func TestBookToString_FormatsBookInfoAsString() {
	input := Book{
		Title:  "Sea Room",
		Author: "Adam Nicolson",
		Copies: 2,
	}

	want := "Sea Room by Adam Nicolson - 2 copies"
	got := BookToString(input)
	if want != got {
		panic("BookToString: wrong result")
	}
}
