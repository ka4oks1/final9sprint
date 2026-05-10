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
	if size <= 0 || size > SIZE {
		return []int{}
	}

	random := rand.NewSource(time.Now().Unix())

	slick := make([]int, 0, size)
	for i := 0; i < size; i++ {

		slick = append(slick, int(random.Int63()))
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

var mu sync.Mutex

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	chunkLength := len(data) / CHUNKS
	chunksMax := make([]int, 0, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {

		chunk := data[i*chunkLength : (i+1)*chunkLength]
		wg.Add(1)
		go func(data []int) {
			defer wg.Done()
			currMax := maximum(data)
			mu.Lock()
			chunksMax = append(chunksMax, currMax)

			mu.Unlock()

		}(chunk)
	}
	wg.Wait()
	return maximum(chunksMax)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slik := generateRandomElements(SIZE)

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
