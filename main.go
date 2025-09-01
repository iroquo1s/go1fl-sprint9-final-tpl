package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements генерирует массив случайных чисел указанного размера.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}
	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(1000000) // Генерируем случайные целые числа до миллиона
	}
	return data
}

// maximum находит наибольшее значение в массиве и возвращает его вместе с признаком успеха.
func maximum(data []int) (int, bool) {
	if len(data) == 0 {
		return 0, false // Массив пуст
	}
	max := data[0]
	for _, num := range data {
		if num > max {
			max = num
		}
	}
	return max, true
}

// maxChunks находит наибольший элемент в массиве, разбивая его на CHUNKS частей и выполняя обработку параллельно.
func maxChunks(data []int) int {
	chunkSize := len(data) / CHUNKS
	results := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		startIndex := i * chunkSize
		endIndex := startIndex + chunkSize
		if i == CHUNKS-1 {
			endIndex = len(data) // Последняя часть включает остатки
		}
		wg.Add(1)
		go func(start, end int, index int) {
			defer wg.Done()
			maxInChunk, _ := maximum(data[start:end]) // Игнорируем ошибку (она невозможна тут)
			results[index] = maxInChunk
		}(startIndex, endIndex, i)
	}

	wg.Wait()

	finalMax, _ := maximum(results) // Игнорируем ошибку (результаты гарантированно не пусты)
	return finalMax
}

func main() {

	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)

	// Однопоточное решение
	fmt.Println("\nИщем максимальное значение в один поток...")
	startTime := time.Now()
	maxSingleThread, _ := maximum(data)
	elapsedSingleThread := time.Since(startTime)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %.2f ms\n",
		maxSingleThread, float64(elapsedSingleThread.Nanoseconds()/1e6))

	// Многопоточное решение
	fmt.Println("\nИщем максимальное значение в 8 потоков...")
	startTime = time.Now()
	maxMultiThread := maxChunks(data)
	elapsedMultiThread := time.Since(startTime)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %.2f ms\n",
		maxMultiThread, float64(elapsedMultiThread.Nanoseconds()/1e6))

	// Проверка совпадения результатов
	if maxSingleThread != maxMultiThread {
		fmt.Println("Ошибка: результаты отличаются!")
	} else {
		fmt.Println("Однопоточные и многопоточные результаты совпадают.")
	}
}
