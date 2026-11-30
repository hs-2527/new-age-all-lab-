
package main

import "fmt"

type Employee struct {
	Name   string
	Age    int
	Job    string
	Salary float64
}

func main() {
	var emp1, emp2 Employee

	// First Employee
	fmt.Print("Enter name: ")
	fmt.Scan(&emp1.Name)

	fmt.Print("Enter age: ")
	fmt.Scan(&emp1.Age)

	fmt.Print("Enter job: ")
	fmt.Scan(&emp1.Job)

	fmt.Print("Enter salary: ")
	fmt.Scan(&emp1.Salary)

	// Second Employee
	fmt.Print("Enter name: ")
	fmt.Scan(&emp2.Name)

	fmt.Print("Enter age: ")
	fmt.Scan(&emp2.Age)

	fmt.Print("Enter job: ")
	fmt.Scan(&emp2.Job)

	fmt.Print("Enter salary: ")
	fmt.Scan(&emp2.Salary)

	// Display First Employee
	fmt.Println("Name:", emp1.Name)
	fmt.Println("Age:", emp1.Age)
	fmt.Println("Job:", emp1.Job)
	fmt.Println("Salary:", emp1.Salary)

	// Display Second Employee
	fmt.Println("Name:", emp2.Name)
	fmt.Println("Age:", emp2.Age)
	fmt.Println("Job:", emp2.Job)
	fmt.Println("Salary:", emp2.Salary)
}
