package sample

func A() {} // want "func A"

func B() {} // want `func B`

/* want "func C" */ func C() {}

// see below // want +2 "func D"
//
func D() {}
