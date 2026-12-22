package search

// Binary returns the index of target in a slice sorted in ascending order,
// or -1 if target is absent.
func Binary(from []int, target int) int {
	low, high := 0, len(from)-1
	for low <= high {
		mid := low + (high-low)/2
		switch {
		case target < from[mid]:
			high = mid - 1
		case target > from[mid]:
			low = mid + 1
		default:
			return mid
		}
	}
	return -1
}

// Interpolation returns the index of target in a slice sorted in ascending
// order, or -1 if target is absent. Values are assumed to be roughly uniform.
func Interpolation(from []int, target int) int {
	low, high := 0, len(from)-1
	for low <= high && target >= from[low] && target <= from[high] {
		if from[high] == from[low] {
			if from[low] == target {
				return low
			}
			return -1
		}
		mid := low + (target-from[low])*(high-low)/(from[high]-from[low])
		if mid < low || mid > high {
			return -1
		}
		switch {
		case target < from[mid]:
			high = mid - 1
		case target > from[mid]:
			low = mid + 1
		default:
			return mid
		}
	}
	return -1
}

// Fibonacci returns the index of target in a slice sorted in ascending
// order, or -1 if target is absent.
func Fibonacci(from []int, target int) int {
	n := len(from)
	if n == 0 {
		return -1
	}

	fibM2, fibM1 := 0, 1
	fibM := fibM1 + fibM2
	for fibM < n {
		fibM2 = fibM1
		fibM1 = fibM
		fibM = fibM1 + fibM2
	}

	offset := -1
	for fibM > 1 {
		i := offset + fibM2
		if i >= n-1 {
			i = n - 1
		}
		switch {
		case from[i] < target:
			fibM = fibM1
			fibM1 = fibM2
			fibM2 = fibM - fibM1
			offset = i
		case from[i] > target:
			fibM = fibM2
			fibM1 = fibM1 - fibM2
			fibM2 = fibM - fibM1
		default:
			return i
		}
	}
	if fibM1 == 1 && offset+1 < n && from[offset+1] == target {
		return offset + 1
	}
	return -1
}

func fib(n int) int {
	if n < 2 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func fibSlice(n int) []int {
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = fib(i)
	}
	return out
}
