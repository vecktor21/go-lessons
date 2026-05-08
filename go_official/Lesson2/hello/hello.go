package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
	log.SetPrefix("greetings: ")
	log.SetFlags(0)
	message, err := greetings.Hello("Kirill")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)

	messages, err := greetings.Hellos([]string{"Denis", "Kirill", "Artem"})
	if err != nil {
		log.Fatal(err)
	}
	for _, mess := range messages {
		fmt.Println(mess)
	}
}
