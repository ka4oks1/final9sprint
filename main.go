package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return nil
	}
	slick := make([]int, 0, size)
	for i := 0; i < size; i++ {

		slick = append(slick, rand.Int())
	}
	return slick
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	return slices.Max(data)
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	if len(data) == 0 {
		return 0
	}
	chunkLength := len(data) / CHUNKS
	lastChunkLength := len(data) % CHUNKS
	chunksMax := make([]int, CHUNKS)

	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {

		var chunk []int
		if i == CHUNKS-1 {
			chunk = data[i*chunkLength : (i+1)*chunkLength+lastChunkLength]
		} else {
			chunk = data[i*chunkLength : (i+1)*chunkLength]
		}

		wg.Add(1)
		go func(data []int) {
			defer wg.Done()

			currMax := maximum(data)
			chunksMax[i] = currMax

		}(chunk)
	}
	wg.Wait()
	return maximum(chunksMax)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slik := generateRandomElements(SIZE + 1)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	timeStart := time.Now()
	max := maximum(slik)
	elapsed := time.Since(timeStart).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d us\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	timeStart = time.Now()
	max = maxChunks(slik)
	elapsed = time.Since(timeStart).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d us\n", max, elapsed)
}
