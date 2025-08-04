package unused

import "fmt"

func UnusedFunction() {
	fmt.Println("This function is unused")

	indirectUnreachable()
}

func indirectUnreachable() {
	fmt.Println("This function is unreachable")
}
