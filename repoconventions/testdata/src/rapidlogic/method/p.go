package p

type T struct{ n int }

func (t *T) Next() {
	t.n++
}
