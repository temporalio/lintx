package alsoincluded

func dereference() {
	var p *int
	print(*p) // want "nil"
}
