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

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size < 1 {
		return nil
	}

	elements := make([]int, size)

	for i := range size {
		elements[i] = rand.Int()
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	count := len(data)

	if count < 1 {
		return 0
	}

	if count == 1 {
		return data[0]
	}

	max := data[0]

	for _, val := range data[1:] {
		if val > max {
			max = val
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	count := len(data)

	if count < 2*CHUNKS {
		return maximum(data)
	}

	elements := make([]int, CHUNKS)

	var wg sync.WaitGroup

	len := count / CHUNKS
	for i := range CHUNKS {
		start, end := i*len, i*len+len

		wg.Add(1)
		go func(data []int) {
			defer wg.Done()

			elements[i] = maximum(data)
		}(data[start:end])
	}

	wg.Wait()

	return maximum(elements)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
