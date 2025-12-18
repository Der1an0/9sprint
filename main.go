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
	// Если слайс пустой
	if size <= 0 {
		return []int{}
	}
	// Генерация случайных чисел

	// Создаем слайс
	data := make([]int, size)
	// Заполняем слайсл числами
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(size) + 1
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) (int, error) {

	// если длина 0
	if len(data) == 0 {
		return 0, fmt.Errorf("cannot find maximum in empty slice")
	}
	// создаем максимум первым элементом
	max := data[0]
	// перебираем все значения слайса
	for i := 0; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max, nil
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	var wg sync.WaitGroup

	// если длина 0
	if len(data) == 0 {
		return 0
	}

	// определяем размер чанка
	chunkSize := len(data) / CHUNKS

	maxValues := make([]int, CHUNKS)

	// создаем WaitGroup для синхронизации горутин
	wg.Add(CHUNKS)

	// мьютекс для безопасной записи в слайс (хотя каждая горутина пишет в свой индекс)
	var mu sync.Mutex

	// запускаем горутины для поиска максимума в каждом чанке
	for i := 0; i < CHUNKS; i++ {
		// ыычисляем начальный и конечный индексы для текущего чанка
		start := i * chunkSize
		end := (i + 1) * chunkSize

		// для последнего чанка берем все оставшиеся элементы
		if i == CHUNKS-1 {
			end = len(data)
		}

		// запускаем горутину для обработки чанка
		go func(chunk []int, chunkIndex int) {
			defer wg.Done()

			// находим максимум в текущем чанке
			if len(chunk) == 0 {
				maxValues[chunkIndex] = 0
				return
			}

			chunkMax := chunk[0]
			for j := 1; j < len(chunk); j++ {
				if chunk[j] > chunkMax {
					chunkMax = chunk[j]
				}
			}

			// записываем результат в слайс максимумов
			mu.Lock()
			maxValues[chunkIndex] = chunkMax
			mu.Unlock()
		}(data[start:end], i)
	}

	// ожидаем завершения всех горутин
	wg.Wait()

	// находим максимальное значение среди всех максимумов
	overallMax := maxValues[0]
	for i := 1; i < CHUNKS; i++ {
		if maxValues[i] > overallMax {
			overallMax = maxValues[i]
		}
	}

	return overallMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max, err := maximum(data)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

}
