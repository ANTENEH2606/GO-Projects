package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Product struct {
	ID    string
	Name  string
	Price float64
	Stock int
}

var products = []Product{
	{ID: "p1", Name: "Laptop", Price: 999, Stock: 15},
	{ID: "p2", Name: "Phone", Price: 699, Stock: 30},
}

func addProduct(name string, price float64, stock int) Product {
	id := fmt.Sprintf("p%d", len(products)+1)
	newProduct := Product{ID: id, Name: name, Price: price, Stock: stock}
	products = append(products, newProduct)
	return newProduct
}

func getLowStockProducts(threshold int) []Product {
	var lowStock []Product
	for _, p := range products {
		if p.Stock < threshold {
			lowStock = append(lowStock, p)
		}
	}
	return lowStock
}

func updateStock(id string, quantity int) (*Product, error) {
	for i, p := range products {
		if p.ID == id {
			products[i].Stock += quantity
			return &products[i], nil
		}
	}
	return nil, fmt.Errorf("product with ID %s not found", id)
}

func updatePrice(id string, price float64) (*Product, error) {
    for i, p := range products {
        if p.ID == id {
            products[i].Price = price
            return &products[i], nil
        }
    }
    return nil, fmt.Errorf("product with ID %s not found", id)
}

func discontinueProduct(id string) error {
	index := -1
	for i, p := range products {
		if p.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		return fmt.Errorf("product with ID %s not found", id)
	}
	products = append(products[:index], products[index+1:]...)
	return nil
}

func printProducts(ps []Product) {
	if len(ps) == 0 {
		fmt.Println("  (none)")
		return
	}
	for _, p := range ps {
		fmt.Printf("  %s: %-15s Price: $%7.2f  Stock: %d\n", p.ID, p.Name, p.Price, p.Stock)
	}
}

func renderProducts() {
	fmt.Println("\nCurrent Products:")
	printProducts(products)
}

func renderLowStock(threshold int) {
	fmt.Printf("\nProducts with stock below %d:\n", threshold)
	printProducts(getLowStockProducts(threshold))
}

func readLine(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text()), nil
	}
	return "", scanner.Err()
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		renderProducts()
		fmt.Println("\nOptions:")
		fmt.Println(" 1. Add product")
		fmt.Println(" 2. Update stock")
		fmt.Println(" 3. Discontinue product")
		fmt.Println(" 4. Show low stock products")
		fmt.Println(" 5. Exit")

		choice, err := readLine(scanner, "Choose an option: ")
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		switch choice {
		case "1":
			name, err := readLine(scanner, "Enter product name: ")
			if err != nil || name == "" {
				fmt.Println("Invalid product name.")
				continue
			}

			priceStr, err := readLine(scanner, "Enter product price: ")
			if err != nil {
				fmt.Println("Error reading price.")
				continue
			}
			price, err := strconv.ParseFloat(priceStr, 64)
			if err != nil || price < 0 {
				fmt.Println("Invalid price.")
				continue
			}

			stockStr, err := readLine(scanner, "Enter product stock: ")
			if err != nil {
				fmt.Println("Error reading stock.")
				continue
			}
			stock, err := strconv.Atoi(stockStr)
			if err != nil || stock < 0 {
				fmt.Println("Invalid stock number.")
				continue
			}

			newProduct := addProduct(name, price, stock)
			fmt.Println("Added product:", newProduct)

		case "2":
			id, err := readLine(scanner, "Enter product ID to update stock: ")
			if err != nil || id == "" {
				fmt.Println("Invalid product ID.")
				continue
			}

			quantityStr, err := readLine(scanner, "Enter stock change (e.g. -5 or 10): ")
			if err != nil {
				fmt.Println("Error reading stock change.")
				continue
			}
			quantity, err := strconv.Atoi(quantityStr)
			if err != nil {
				fmt.Println("Invalid number for stock change.")
				continue
			}

			updatedProduct, err := updateStock(id, quantity)
			if err != nil {
				fmt.Println(err)
				continue
			}
			
			priceStr, err := readLine(scanner, "Enter new price or leave empty to keep current: ")
            if err != nil {
                fmt.Println("Error reading price.")
                continue
            }
            if priceStr != "" {
                price, err := strconv.ParseFloat(priceStr, 64)
                if err != nil || price < 0 {
                    fmt.Println("Invalid price entered, skipping price update.")
                } else {
                    updatedProduct, err = updatePrice(id, price)
                    if err != nil {
                        fmt.Println(err)
                        continue
                    }
                }
            }

            fmt.Println("Updated product:", *updatedProduct)
        

		case "3":
			id, err := readLine(scanner, "Enter product ID to discontinue: ")
			if err != nil || id == "" {
				fmt.Println("Invalid product ID.")
				continue
			}

			err = discontinueProduct(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Product discontinued.")
			}

		case "4":
			threshStr, err := readLine(scanner, "Enter stock threshold (default 10): ")
			if err != nil {
				fmt.Println("Error reading threshold. Using default 10.")
				threshStr = "10"
			}

			threshold, err := strconv.Atoi(threshStr)
			if err != nil || threshold < 0 {
				fmt.Println("Invalid threshold. Using default 10.")
				threshold = 10
			}

			renderLowStock(threshold)

		case "5":
			fmt.Println("Exiting program.")
			return

		default:
			fmt.Println("Invalid option. Please choose 1-5.")
		}
	}
}
