
package main

import "fmt"

// Function to calculate factorial
func factorial(n int) int {
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result
}

// Function to calculate power
func power(base, exponent int) int {
	result := 1
	for i := 1; i <= exponent; i++ {
		result *= base
	}
	return result
}

// Function to reverse a string
func reverseString(str string) string {
	runes := []rune(str)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// Function to count vowels
func countVowels(str string) int {
	count := 0

	for _, ch := range str {
		switch ch {
		case 'a', 'e', 'i', 'o', 'u',
			'A', 'E', 'I', 'O', 'U':
			count++
		}
	}

	return count
}

func main() {
	fmt.Println("Factorial of 7 is:", factorial(7))

	fmt.Println("7 raised to the power of 11 is:", power(7, 11))

	str := "sana"

	fmt.Printf("Reversed string of '%s' is: '%s'\n",
		str, reverseString(str))

	fmt.Printf("Number of vowels in '%s' is: %d\n",
		str, countVowels(str))
}
