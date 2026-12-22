package sort

// Ints sorts values in ascending order. Each function copies nothing;
// callers that need the original slice should clone it first.

func Bubble(data []int) {
	n := len(data)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if data[i] > data[j] {
				data[i], data[j] = data[j], data[i]
			}
		}
	}
}

func BubbleOptimized(data []int) {
	n := len(data)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			if data[j] > data[j+1] {
				data[j], data[j+1] = data[j+1], data[j]
				swapped = true
			}
		}
		if !swapped {
			return
		}
	}
}

func Selection(data []int) {
	n := len(data)
	for i := 0; i < n; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			if data[j] < data[min] {
				min = j
			}
		}
		if min != i {
			data[i], data[min] = data[min], data[i]
		}
	}
}

func Insertion(data []int) {
	for i := 1; i < len(data); i++ {
		key := data[i]
		j := i - 1
		for j >= 0 && data[j] > key {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = key
	}
}

func Shell(data []int) {
	n := len(data)
	for gap := n / 2; gap > 0; gap /= 2 {
		for i := gap; i < n; i++ {
			key := data[i]
			j := i
			for j >= gap && data[j-gap] > key {
				data[j] = data[j-gap]
				j -= gap
			}
			data[j] = key
		}
	}
}

func Quick(data []int) {
	quick(data, 0, len(data)-1)
}

func quick(data []int, low, high int) {
	if low >= high {
		return
	}
	p := partition(data, low, high)
	quick(data, low, p-1)
	quick(data, p+1, high)
}

func partition(data []int, low, high int) int {
	pivot := data[high]
	i := low
	for j := low; j < high; j++ {
		if data[j] < pivot {
			data[i], data[j] = data[j], data[i]
			i++
		}
	}
	data[i], data[high] = data[high], data[i]
	return i
}
