package main

import (
	"fmt"
)

var version = "dev"

func main() {
	fmt.Println("myclient", version)
	fmt.Println("Program wykonuje zadanie...")
	fmt.Printf("Hello World")
	
	fmt.Print("Naciśnij Enter, aby zakończyć...")
	fmt.Scanln()
}