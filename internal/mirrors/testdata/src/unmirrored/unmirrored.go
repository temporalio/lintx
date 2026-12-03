package unmirrored

func flagged() {}

// A rule that mirrors nothing ignores every other linter's comments.
func calls() {
	flagged() // want "call of flagged"
	flagged() //nolint:revive // want "call of flagged"
	//revive:disable-next-line:defer
	flagged() // want "call of flagged"
	//lint:ignore SA1019 reason
	flagged() // want "call of flagged"
}
