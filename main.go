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
	if size <= 0 {
		return []int{}
	}
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rnd.Intn(size * 10) // Генерация чисел от 0 до size * 10
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data {
		if v > max {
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

	chunkSize := len(data) / CHUNKS
	var wg sync.WaitGroup
	maxChan := make(chan int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			localMax := data[start]
			for j := start; j < end; j++ {
				if data[j] > localMax {
					localMax = data[j]
				}
			}
			maxChan <- localMax
		}(i*chunkSize, (i+1)*chunkSize)
	}

	// Обработка оставшихся элементов, если размер слайса не делится нацело на CHUNKS
	if len(data)%CHUNKS != 0 {
		wg.Add(1)
		go func(start int) {
			defer wg.Done()
			localMax := data[start]
			for j := start; j < len(data); j++ {
				if data[j] > localMax {
					localMax = data[j]
				}
			}
			maxChan <- localMax
		}(CHUNKS * chunkSize)
	}

	wg.Wait()
	close(maxChan)

	globalMax := <-maxChan
	for v := range maxChan {
		if v > globalMax {
			globalMax = v
		}
	}
	return globalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
