
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Item struct {
	ID       int
	Name     string
	Quantity int
	Price    float64
}

var inventory = make(map[int]Item)

func AddItem(item Item) {
	inventory[item.ID] = item
	fmt.Println("Item added successfully.")
}

func ViewItems() {
	if len(inventory) == 0 {
		fmt.Println("No items found.")
		return
	}

	fmt.Println("\n----- Inventory Items -----")
	for _, item := range inventory {
		fmt.Printf("ID: %d | Name: %s | Quantity: %d | Price: %.2f\n",
			item.ID, item.Name, item.Quantity, item.Price)
	}
}

func UpdateItem(id int, quantity int, price float64) {
	item, exists := inventory[id]

	if !exists {
		fmt.Println("Item not found.")
		return
	}

	item.Quantity = quantity
	item.Price = price
	inventory[id] = item

	fmt.Println("Item updated successfully.")
}

func RemoveItem(id int) {
	if _, exists := inventory[id]; !exists {
		fmt.Println("Item not found.")
		return
	}

	delete(inventory, id)
	fmt.Println("Item removed successfully.")
}

func ShowInventorySummary() {
	if len(inventory) == 0 {
		fmt.Println("Inventory is empty.")
		return
	}

	totalItems := 0
	totalValue := 0.0

	for _, item := range inventory {
		totalItems += item.Quantity
		totalValue += float64(item.Quantity) * item.Price
	}

	fmt.Println("\n----- Inventory Summary -----")
	fmt.Println("Total Products:", len(inventory))
	fmt.Println("Total Quantity:", totalItems)
	fmt.Printf("Total Inventory Value: %.2f\n", totalValue)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n===== Inventory Management =====")
		fmt.Println("1. Add item")
		fmt.Println("2. View items")
		fmt.Println("3. Update item")
		fmt.Println("4. Remove item")
		fmt.Println("5. Show inventory summary")
		fmt.Println("6. Exit")
		fmt.Print("Enter your choice: ")

		choiceText, _ := reader.ReadString('\n')
		choice, err := strconv.Atoi(strings.TrimSpace(choiceText))

		if err != nil {
			fmt.Println("Invalid choice.")
			continue
		}

		switch choice {

		case 1:
			var item Item

			fmt.Print("Enter item ID: ")
			fmt.Scanln(&item.ID)

			fmt.Print("Enter item name: ")
			name, _ := reader.ReadString('\n')
			item.Name = strings.TrimSpace(name)

			fmt.Print("Enter quantity: ")
			fmt.Scanln(&item.Quantity)

			fmt.Print("Enter price: ")
			fmt.Scanln(&item.Price)

			AddItem(item)

		case 2:
			ViewItems()

		case 3:
			var id, quantity int
			var price float64

			fmt.Print("Enter item ID: ")
			fmt.Scanln(&id)

			fmt.Print("Enter new quantity: ")
			fmt.Scanln(&quantity)

			fmt.Print("Enter new price: ")
			fmt.Scanln(&price)

			UpdateItem(id, quantity, price)

		case 4:
			var id int
			fmt.Print("Enter item ID: ")
			fmt.Scanln(&id)

			RemoveItem(id)

		case 5:
			ShowInventorySummary()

		case 6:
			fmt.Println("Exiting Inventory Management System.")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
