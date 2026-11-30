
package main

import "fmt"

func changeValue(ptr *int) {
	*ptr = 20
}

func main() {
	num := 30

	// Pointer demonstration
	fmt.Println(num)

	ptr := &num
	fmt.Println(ptr)
	fmt.Println(*ptr)

	// Changing value using pointer
	fmt.Println("Before change:", num)

	changeValue(&num)

	fmt.Println("After change:", num)

	// Other data types
	str := "XYZ"
	fmt.Println(str)

	floatNum := 87.7
	fmt.Println(floatNum)

	intNum := 94
	fmt.Println(intNum)
}
