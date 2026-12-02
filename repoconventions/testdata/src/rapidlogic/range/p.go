package p

func F(x int, ch chan int) error {
	for range ch {
	}
	return nil
}
