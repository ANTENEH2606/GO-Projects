# Product Inventory CLI Application in Go

This is a command-line interface (CLI) program written in Go to manage a product inventory. It allows users to add new products, update stock quantities, discontinue products, and view products running low on stock. 

## Features

- Maintain a list of products with ID, name, price, and stock quantity.
- Add new products with user-defined name, price, and stock.
- Update the stock for existing products by their ID.
- Discontinue (delete) products by their ID.
- View products with stock quantities below a specified threshold.
- Validates user input and provides error messages for invalid entries.
- Clear, interactive menu-driven interface in the terminal.

## How to Run

1. Save the code in a file, for example `inventory.go`.
2. Open your terminal and navigate to the directory containing `inventory.go`.
3. Run the application with `go run main.go`:

## Usage

After running, the program repeatedly displays the current products and a menu of options:

Current Products:
p1: Laptop Price: $ 999.00 Stock: 15
p2: Phone Price: $ 699.00 Stock: 30

Options:

1.Add product

2.Update stock

3.Discontinue product

4.Show low stock products

5.Exit
Choose an option:

- **1. Add product:** Enter product name, price, and stock quantity. The program assigns a unique product ID automatically.
- **2. Update stock:** Enter the product ID and the quantity to add (positive number) or remove (negative number) from stock.
- **3. Discontinue product:** Remove a product by entering its ID.
- **4. Show low stock products:** Enter a threshold number to list products with stock below this value (defaults to 10 if invalid input).
- **5. Exit:** Closes the program.

## Input Validation

- Product names cannot be empty.
- Price and stock must be non-negative numbers.
- Stock update quantity can be negative or positive.
- Product IDs must exist to update or discontinue.
- Invalid inputs prompt error messages and re-display the menu.

