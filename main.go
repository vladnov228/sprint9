package main

import (
	"fmt"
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

  for i := range data {
    data[i] = rand.Intn(1_000_000) + 1
  }
  return data

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
  if len(data) == 0 {
    return 0
  }
  max := data[0]

  for _, v := range data[1:] {
    if v > max {
      max = v
    }
  }
  return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
 chunkSize := len(data) / CHUNKS
  maxes := make([]int, CHUNKS)
  var wg sync.WaitGroup

  for i := 0; i < CHUNKS; i++ {
    start := i * chunkSize
    end := start + chunkSize
   wg.Add(1)
    go func(idx int, sub []int) {
      defer wg.Done()
      maxes[idx] = maximum(sub)
    }(i, data[start:end])
  }
  wg.Wait()
  return maximum(maxes)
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
