package heap

func TopK[T any](items []T, k int, less func(T, T) bool) []T {
	n := len(items)
	if n < k {
		return items
	}

	result := make([]T, k)
	swap := func(i, j int) { result[i], result[j] = result[j], result[i] }
	for i := range n {
		if i < k {
			result[i] = items[i]
			heapUp(result, i, less, swap)
		} else {
			if less(items[i], result[0]) {
				continue
			}
			result[0] = items[i]
			heapDown(result, k, 0, less, swap)
		}
	}
	return result
}
