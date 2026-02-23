package main

import (
	"errors"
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
func generateRandomElements(size int) ([]int, error) {
	if size <= 0 {
		return nil, errors.New("Invalid slice size: the value must be greater than zero.")
	}
	data := make([]int, size)
	src := rand.NewSource(time.Now().Unix())
	for positionNum, _ := range data {
		data[positionNum] = int(src.Int63()) % 1000
	}
	return data, nil
}

// maximum returns the maximum number of elements.
func maximum(data []int) (int, error) {
	if len(data) == 0 {
		return 0, errors.New("slice is empty")
	}
	num := data[0]
	for _, j := range data {
		if j < 0 {
			return 0, errors.New("slice does not meet the Terms of Reference")
		}
		if num < j {
			num = j
		}
	}
	return num, nil
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) (int, error) {
	if len(data) == 0 {
		return 0, errors.New("slice is empty")
	}
	for _, j := range data {
		if j < 0 {
			return 0, errors.New("slice does not meet the Terms of Reference")
		}
	}
	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	maxValues := make([]int, CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		sizePart := len(data) / CHUNKS
		initIndex := i * sizePart
		finIndex := initIndex + sizePart
		go func(partData []int, i int) {
			defer wg.Done()
			maxNum := partData[0]
			for _, num := range partData {
				if maxNum < num {
					maxNum = num
				}
			}
			maxValues[i] = maxNum
		}(data[initIndex:finIndex], i)
	}
	wg.Wait()
	finMaxNum := maxValues[0]
	for _, num := range maxValues {
		if finMaxNum < num {
			finMaxNum = num
		}
	}
	return finMaxNum, nil
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile) //установка флагов  для логгера
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data, err := generateRandomElements(SIZE)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max, err := maximum(data)
	if err != nil {
		log.Fatal(err)
	}
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max, err = maxChunks(data)
	if err != nil {
		log.Fatal(err)
	}
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
