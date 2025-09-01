package main

import (
	"testing"
)

// Тестируем функцию генерации случайных элементов
func TestGenerateRandomElements(t *testing.T) {
	testCases := []struct {
		input    int
		expected bool
	}{
		{input: 0, expected: false}, // Массив нулевого размера должен вернуть nil
		{input: 10, expected: true},
	}

	for _, tc := range testCases {
		result := generateRandomElements(tc.input)
		if (result != nil && !tc.expected) || (result == nil && tc.expected) {
			t.Errorf("Test failed with input %d: got=%v, want=%v", tc.input, result != nil, tc.expected)
		}
	}
}

// Тестируем функцию нахождения максимума
func TestMaximum(t *testing.T) {
	testCases := []struct {
		input    []int
		expected int
	}{
		{input: []int{1, 2, 3, 4, 5}, expected: 5},
		{input: []int{-1, -2, -3, -4, -5}, expected: -1},
		{input: []int{100}, expected: 100},
		{input: []int{}, expected: 0}, // Проверка случая с пустым массивом
	}

	for _, tc := range testCases {
		result, _ := maximum(tc.input) // Игнорируем второе возвращаемое значение
		if result != tc.expected {
			t.Errorf("Test failed with input %v: got=%d, want=%d", tc.input, result, tc.expected)
		}
	}
}
