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

	var numbers []int

	if size == 0 {
		return nil
	}

	numbers = make([]int, size)

	randSource := rand.NewSource(time.Now().UnixNano())
	randNumber := rand.New(randSource)

	for i := 0; i < size; i++ {
		numbers[i] = randNumber.Int()
	}
	return numbers
	// ваш код здесь
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	var max int

	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	max = data[0]
	for _, v := range data {
		if max < v {
			max = v
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	size := len(data) / CHUNKS

	var (
		maxNumbers []int
		wg         sync.WaitGroup
	)

	maxNumbers = make([]int, CHUNKS)
	if len(maxNumbers) == 0 {
		return 0
	}

	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		go func(i int) {
			defer wg.Done()
			var max int
			var subSlice []int

			firstIndex := size * i
			lastIndex := firstIndex + size
			subSlice = data[firstIndex:lastIndex]

			max = subSlice[0]
			for _, v := range subSlice {
				if max < v {
					max = v
				}
			}
			maxNumbers[i] = max
		}(i)
	}
	wg.Wait()
	maxNum := maximum(maxNumbers)
	return maxNum
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	randomNumbers := generateRandomElements(SIZE)
	// ваш код здесь

	fmt.Println("Ищем максимальное значение в один поток")
	start1 := time.Now()
	max := maximum(randomNumbers)
	elapsed1 := time.Since(start1)

	// ваш код здесь

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed1.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start2 := time.Now()
	max = maxChunks(randomNumbers)
	elapsed2 := time.Since(start2)
	// ваш код здесь

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed2.Microseconds())
}
