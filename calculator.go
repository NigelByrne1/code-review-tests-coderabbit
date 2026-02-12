package main

import (
	"fmt"
	"os"
	"strconv"
)

// Calculator represents a simple calculator with history tracking
type Calculator struct {
	history []string
}

// NewCalculator creates a new Calculator instance
func NewCalculator() *Calculator {
	return &Calculator{
		history: make([]string, 0),
	}
}

// Add adds two numbers and records the operation in history
func (c *Calculator) Add(a, b float64) float64 {
	result := a + b
	c.history = append(c.history, fmt.Sprintf("%.2f + %.2f = %.2f", a, b, result))
	return result
}

// Subtract subtracts b from a and records the operation in history
func (c *Calculator) Subtract(a, b float64) float64 {
	result := a - b
	c.history = append(c.history, fmt.Sprintf("%.2f - %.2f = %.2f", a, b, result))
	return result
}

// Multiply multiplies two numbers and records the operation in history
func (c *Calculator) Multiply(a, b float64) float64 {
	result := a * b
	c.history = append(c.history, fmt.Sprintf("%.2f * %.2f = %.2f", a, b, result))
	return result
}

// Divide divides a by b and records the operation in history
func (c *Calculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	result := a / b
	c.history = append(c.history, fmt.Sprintf("%.2f / %.2f = %.2f", a, b, result))
	return result, nil
}

// GetHistory returns the calculation history
func (c *Calculator) GetHistory() []string {
	return c.history
}

// ClearHistory clears the calculation history
func (c *Calculator) ClearHistory() {
	c.history = make([]string, 0)
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run calculator.go <operation> <num1> <num2>")
		fmt.Println("Operations: add, subtract, multiply, divide")
		os.Exit(1)
	}

	calc := NewCalculator()
	operation := os.Args[1]

	num1, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Printf("Error: Invalid number format for first number: %v\n", err)
		os.Exit(1)
	}

	num2, err := strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		fmt.Printf("Error: Invalid number format for second number: %v\n", err)
		os.Exit(1)
	}

	var result float64
	var err2 error

	switch operation {
	case "add":
		result = calc.Add(num1, num2)
	case "subtract":
		result = calc.Subtract(num1, num2)
	case "multiply":
		result = calc.Multiply(num1, num2)
	case "divide":
		result, err2 = calc.Divide(num1, num2)
		if err2 != nil {
			fmt.Printf("Error: %v\n", err2)
			os.Exit(1)
		}
	default:
		fmt.Printf("Error: Unknown operation '%s'\n", operation)
		os.Exit(1)
	}

	fmt.Printf("Result: %.2f\n", result)
	fmt.Printf("History: %v\n", calc.GetHistory())
}
