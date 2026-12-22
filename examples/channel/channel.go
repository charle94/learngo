package channel

// Produce sends 0..n-1 on queue and then closes it.
func Produce(queue chan<- int, n int) {
	for i := 0; i < n; i++ {
		queue <- i
	}
	close(queue)
}

// Consume reads every value from queue and returns them in order.
func Consume(queue <-chan int) []int {
	var out []int
	for v := range queue {
		out = append(out, v)
	}
	return out
}

// Transfer runs a producer and a consumer on an unbuffered channel
// and returns the values the consumer received.
func Transfer(n int) []int {
	queue := make(chan int)
	done := make(chan []int, 1)
	go Produce(queue, n)
	go func() {
		done <- Consume(queue)
	}()
	return <-done
}
