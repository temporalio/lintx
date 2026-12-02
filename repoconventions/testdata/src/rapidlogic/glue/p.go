package p

func F(x int, ch chan int) error {
	key := Key{ID: x}
	if err := g(key); err != nil {
		return err
	}
	if lastErr != nil {
		return lastErr
	}
	_ = x == 1
	return nil
}
