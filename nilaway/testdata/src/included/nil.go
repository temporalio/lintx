package included

func dereference() {
	var p *int
	print(*p) // want "nil"
}
