package main

import "fmt"

func main() {
	fmt.Println("Books in stock:")
	var title = "'Master and Commander'"
	var author = "Patrick O'Brian"
	fmt.Println(title, "by", author)
	title = "'A Morbig Taste for Bones'"
	author = "Ellis Peters"
	fmt.Println(title, "by", author)
}
