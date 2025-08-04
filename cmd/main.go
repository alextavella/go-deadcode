package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")

	reachable()
}

func unreachable() {
	fmt.Println("This function will never be called")
}

func reachable() {
	fmt.Println("This function is reachable")
}

func Public() {
	fmt.Println("This is a public function but it is unused")
}
