package internal

func Map[T, U any](data []T, f func(T) U) []U {
	out := make([]U, 0, len(data))
	for _, v := range data {
		out = append(out, f(v))
	}
	return out
}
