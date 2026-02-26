package main

import (
	"fmt"
	"log"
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
		return nil
	}
	data := make([]int, size)
	src := rand.New(rand.NewSource(time.Now().Unix()))
	for positionNum, _ := range data {
		data[positionNum] = src.Int()
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) <= 0 {
		return 0
	}
	num := data[0]
	for _, j := range data {
		if num < j {
			num = j
		}
	}
	return num
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	maxValues := make([]int, CHUNKS)
	sizePart := len(data) / CHUNKS
	if len(data) < CHUNKS {
		return maximum(data)
	}
	for i := 0; i < CHUNKS; i++ {
		initIndex := i * sizePart
		finIndex := initIndex + sizePart
		if finIndex > len(data) {
			finIndex = len(data)
		}
		go func(partData []int, i int) {
			defer wg.Done()
			maxNum := maximum(partData)
			maxValues[i] = maxNum
		}(data[initIndex:finIndex], i)
	}
	wg.Wait()
	finMaxNum := maximum(maxValues)
	return finMaxNum
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile) //установка флагов  для логгера
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
