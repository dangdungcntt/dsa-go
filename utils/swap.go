package utils

func SwapFunc[T any](items []T) func(int, int) {
	return func(i, j int) { items[i], items[j] = items[j], items[i] }
}
