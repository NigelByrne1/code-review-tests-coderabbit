package main

import (
	"testing"
)

func TestCalculator_Add(t *testing.T) {
	calc := NewCalculator()
	result := calc.Add(2, 3)
	if result != 5 {
		t.Errorf("Expected 5, got %.2f", result)
	}

	result = calc.Add(-1, 1)
	if result != 0 {
		t.Errorf("Expected 0, got %.2f", result)
	}
}

func TestCalculator_Subtract(t *testing.T) {
	calc := NewCalculator()
	result := calc.Subtract(5, 3)
	if result != 2 {
		t.Errorf("Expected 2, got %.2f", result)
	}

	result = calc.Subtract(0, 5)
	if result != -5 {
		t.Errorf("Expected -5, got %.2f", result)
	}
}

func TestCalculator_Multiply(t *testing.T) {
	calc := NewCalculator()
	result := calc.Multiply(3, 4)
	if result != 12 {
		t.Errorf("Expected 12, got %.2f", result)
	}

	result = calc.Multiply(-2, 3)
	if result != -6 {
		t.Errorf("Expected -6, got %.2f", result)
	}
}

func TestCalculator_Divide(t *testing.T) {
	calc := NewCalculator()
	result, err := calc.Divide(10, 2)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != 5 {
		t.Errorf("Expected 5, got %.2f", result)
	}

	result, err = calc.Divide(7, 2)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != 3.5 {
		t.Errorf("Expected 3.5, got %.2f", result)
	}
}

func TestCalculator_DivideByZero(t *testing.T) {
	calc := NewCalculator()
	_, err := calc.Divide(10, 0)
	if err == nil {
		t.Error("Expected error for division by zero, got nil")
	}
}

func TestCalculator_History(t *testing.T) {
	calc := NewCalculator()
	calc.Add(1, 2)
	calc.Subtract(5, 3)
	history := calc.GetHistory()
	if len(history) != 2 {
		t.Errorf("Expected history length 2, got %d", len(history))
	}
}

func TestCalculator_ClearHistory(t *testing.T) {
	calc := NewCalculator()
	calc.Add(1, 2)
	calc.ClearHistory()
	history := calc.GetHistory()
	if len(history) != 0 {
		t.Errorf("Expected empty history, got length %d", len(history))
	}
}
