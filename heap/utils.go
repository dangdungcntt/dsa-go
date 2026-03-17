package heap

func heapUp[T any](items []T, i int, less func(T, T) bool, swap func(int, int)) {
	for i > 0 {
		parent := (i - 1) / 2
		if parent < 0 || less(items[parent], items[i]) {
			return
		}
		swap(parent, i)
		i = parent
	}
}

func heapDown[T any](items []T, n int, i int, less func(T, T) bool, swap func(int, int)) {
	for {
		largest := i
		left := 2*i + 1
		right := 2*i + 2

		if left < n && less(items[left], items[largest]) {
			largest = left
		}
		if right < n && less(items[right], items[largest]) {
			largest = right
		}

		if largest == i {
			return
		}

		swap(i, largest)
		i = largest
	}
}
