package honour

func flagged() {}

func calls() {
	flagged() // want "call of flagged"
	flagged() //nolint:revive // the mirrored linter
	flagged() //nolint:gocritic // the other mirrored linter
	flagged() //nolint:errcheck // want "call of flagged"
	flagged() //nolint // every linter
	//nolint:revive // covers the whole statement below
	func() {
		flagged()
	}()
	//revive:disable-next-line:defer
	flagged()
	flagged() //revive:disable-line:exported // want "call of flagged"
	//lint:ignore SA1019 not mirrored
	flagged() // want "call of flagged"
	//revive:disable:defer
	flagged()
	//revive:enable:defer
	flagged() // want "call of flagged"
}

func mixed() {
	flagged() // want "call of flagged"
	flagged() //nolint:revive // want "call of flagged"
	flagged() //nolint:revive,gocritic // both mirrored checks
}
