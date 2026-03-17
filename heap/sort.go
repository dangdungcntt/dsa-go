package heap

func Sort[T any](items []T, less func(T, T) bool, swap func(int, int)) {
	n := len(items)
	if n < 2 {
		return
	}

	for i := n/2 - 1; i >= 0; i-- {
		heapDown(items, n, i, less, swap)
	}

	for i := n - 1; i > 0; i-- {
		swap(0, i)
		heapDown(items, i, 0, less, swap)
	}
}
