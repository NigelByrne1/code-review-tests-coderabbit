package main

import (
	"fmt"
	"math"
)

// AdvancedCalculator extends Calculator with advanced operations
type AdvancedCalculator struct {
	*Calculator
}

// NewAdvancedCalculator creates a new AdvancedCalculator instance
func NewAdvancedCalculator() *AdvancedCalculator {
	return &AdvancedCalculator{
		Calculator: NewCalculator(),
	}
}

// Power calculates base raised to the power of exponent
func (ac *AdvancedCalculator) Power(base, exponent float64) float64 {
	result := math.Pow(base, exponent)
	ac.history = append(ac.history, fmt.Sprintf("%.2f ^ %.2f = %.2f", base, exponent, result))
	return result
}

// Sqrt calculates square root of a number
func (ac *AdvancedCalculator) Sqrt(number float64) float64 {
	if number < 0 {
		fmt.Println("Error: Cannot calculate square root of negative number")
		return 0
	}
	result := math.Sqrt(number)
	ac.history = append(ac.history, fmt.Sprintf("sqrt(%.2f) = %.2f", number, result))
	return result
}

// Factorial calculates factorial of a number
func (ac *AdvancedCalculator) Factorial(n int) int {
	if n < 0 {
		fmt.Println("Error: Factorial not defined for negative numbers")
		return 0
	}
	if n == 0 || n == 1 {
		return 1
	}
	result := 1
	for i := 2; i <= n; i++ {
		result = result * i
	}
	ac.history = append(ac.history, fmt.Sprintf("factorial(%d) = %d", n, result))
	return result
}

// Percentage calculates percentage of a value
func (ac *AdvancedCalculator) Percentage(value, percent float64) float64 {
	result := (value * percent) / 100
	ac.history = append(ac.history, fmt.Sprintf("%.2f%% of %.2f = %.2f", percent, value, result))
	return result
}

// Average calculates average of a slice of numbers
func (ac *AdvancedCalculator) Average(numbers []float64) float64 {
	if len(numbers) == 0 {
		fmt.Println("Error: Cannot calculate average of empty slice")
		return 0
	}
	total := 0.0
	for i := 0; i < len(numbers); i++ {
		total = total + numbers[i]
	}
	result := total / float64(len(numbers))
	ac.history = append(ac.history, fmt.Sprintf("average(%v) = %.2f", numbers, result))
	return result
}

// MaxValue finds maximum value in a slice
func (ac *AdvancedCalculator) MaxValue(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}
	maxVal := numbers[0]
	for i := 1; i < len(numbers); i++ {
		if numbers[i] > maxVal {
			maxVal = numbers[i]
		}
	}
	return maxVal
}

// MinValue finds minimum value in a slice
func (ac *AdvancedCalculator) MinValue(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}
	minVal := numbers[0]
	for i := 1; i < len(numbers); i++ {
		if numbers[i] < minVal {
			minVal = numbers[i]
		}
	}
	return minVal
}
