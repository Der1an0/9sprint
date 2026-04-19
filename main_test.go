package main

// Пишите тесты в этом файле
import (
	"math/rand"
	"testing"
	"time"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест 1: Нормальный размер
	t.Run("PositiveSize", func(t *testing.T) {
		size := 100
		data := generateRandomElements(size)

		if len(data) != size {
			t.Errorf("Ожидалась длина %d, получено %d", size, len(data))
		}

		// Проверяем, что все элементы положительные
		for i, val := range data {
			if val <= 0 {
				t.Errorf("Элемент %d не положительный: %d", i, val)
			}
			if val > 1_000_000 {
				t.Errorf("Элемент %d превышает максимальное значение: %d", i, val)
			}
		}
	})

	// Тест 2: Размер 0
	t.Run("ZeroSize", func(t *testing.T) {
		data := generateRandomElements(0)

		if data == nil {
			t.Error("Для размера 0 не должен возвращаться nil")
		}
		if len(data) != 0 {
			t.Errorf("Для размера 0 ожидался пустой слайс, получена длина %d", len(data))
		}
	})

	// Тест 3: Отрицательный размер
	t.Run("NegativeSize", func(t *testing.T) {
		data := generateRandomElements(-10)

		if data == nil {
			t.Error("Для отрицательного размера не должен возвращаться nil")
		}
		if len(data) != 0 {
			t.Errorf("Для отрицательного размера ожидался пустой слайс, получена длина %d", len(data))
		}
	})

	// Тест 4: Размер 1
	t.Run("SizeOne", func(t *testing.T) {
		data := generateRandomElements(1)

		if len(data) != 1 {
			t.Errorf("Ожидалась длина 1, получено %d", len(data))
		}
		if data[0] <= 0 || data[0] > 1_000_000 {
			t.Errorf("Элемент не в диапазоне 1-1,000,000: %d", data[0])
		}
	})

	// Тест 5: Большой размер
	t.Run("LargeSize", func(t *testing.T) {
		size := 1_000_000
		data := generateRandomElements(size)

		if len(data) != size {
			t.Errorf("Ожидалась длина %d, получено %d", size, len(data))
		}

		// Проверяем случайность на нескольких элементах
		uniqueValues := make(map[int]bool)
		for i := 0; i < 1000 && i < len(data); i++ {
			uniqueValues[data[i]] = true
		}

		// Должно быть много уникальных значений
		if len(uniqueValues) < 800 {
			t.Errorf("Мало уникальных значений среди первых 1000: %d", len(uniqueValues))
		}
	})

	// Тест 6: Разные вызовы дают разные результаты
	t.Run("DifferentCalls", func(t *testing.T) {
		rand.Seed(time.Now().UnixNano())
		data1 := generateRandomElements(100)
		time.Sleep(1 * time.Millisecond) // Ждем, чтобы seed изменился
		data2 := generateRandomElements(100)

		same := true
		for i := 0; i < len(data1) && i < len(data2); i++ {
			if data1[i] != data2[i] {
				same = false
				break
			}
		}

		if same {
			t.Error("Два вызова с разным временем должны давать разные результаты")
		}
	})
}

func TestMaximum(t *testing.T) {
	// Тест 1: Нормальный слайс
	t.Run("NormalSlice", func(t *testing.T) {
		data := []int{3, 7, 2, 9, 1, 5}
		expected := 9

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 2: Пустой слайс
	t.Run("EmptySlice", func(t *testing.T) {
		data := []int{}

		result, err := maximum(data)

		if err == nil {
			t.Error("Ожидалась ошибка для пустого слайса")
		}
		if result != 0 {
			t.Errorf("Ожидалось 0, получено %d", result)
		}
		expectedError := "cannot find maximum in empty slice"
		if err.Error() != expectedError {
			t.Errorf("Ожидалась ошибка '%s', получено '%s'", expectedError, err.Error())
		}
	})

	// Тест 3: Nil слайс
	t.Run("NilSlice", func(t *testing.T) {
		var data []int = nil

		result, err := maximum(data)

		if err == nil {
			t.Error("Ожидалась ошибка для nil слайса")
		}
		if result != 0 {
			t.Errorf("Ожидалось 0, получено %d", result)
		}
	})

	// Тест 4: Один элемент
	t.Run("SingleElement", func(t *testing.T) {
		data := []int{42}
		expected := 42

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 5: Все отрицательные числа
	t.Run("AllNegative", func(t *testing.T) {
		data := []int{-10, -5, -20, -1, -15}
		expected := -1

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 6: С положительными и отрицательными числами
	t.Run("MixedNumbers", func(t *testing.T) {
		data := []int{-10, 0, 5, -3, 10, -7}
		expected := 10

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 7: Все элементы одинаковые
	t.Run("AllEqual", func(t *testing.T) {
		data := []int{7, 7, 7, 7, 7}
		expected := 7

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 8: Максимум в начале
	t.Run("MaxAtStart", func(t *testing.T) {
		data := []int{100, 1, 2, 3, 4, 5}
		expected := 100

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 9: Максимум в конце
	t.Run("MaxAtEnd", func(t *testing.T) {
		data := []int{1, 2, 3, 4, 5, 100}
		expected := 100

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 10: Большой слайс
	t.Run("LargeSlice", func(t *testing.T) {
		size := 100000
		data := make([]int, size)

		// Заполняем числами от 1 до size
		for i := 0; i < size; i++ {
			data[i] = i + 1
		}

		// Перемешиваем
		rand.Shuffle(size, func(i, j int) {
			data[i], data[j] = data[j], data[i]
		})

		expected := size
		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 11: Слайс с нулевыми значениями
	t.Run("WithZeros", func(t *testing.T) {
		data := []int{0, 0, 5, 0, 10, 0}
		expected := 10

		result, err := maximum(data)

		if err != nil {
			t.Errorf("Не ожидалась ошибка: %v", err)
		}
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})
}
