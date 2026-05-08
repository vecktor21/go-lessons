package main

import (
	"fmt"

	"rsc.io/quote"
)

func main() {
	name := "hello world"
	fmt.Println(name)
	fmt.Println(name)

	fmt.Println(quote.Go())
}
