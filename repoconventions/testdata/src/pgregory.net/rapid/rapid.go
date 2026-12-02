package rapid

type T struct{}

func Check(t any, prop func(*T)) {}

func MakeCheck(prop func(*T)) func(any) { return nil }

func MakeFuzz(prop func(*T)) func(any, []byte) { return nil }

func Int() int { return 0 }
