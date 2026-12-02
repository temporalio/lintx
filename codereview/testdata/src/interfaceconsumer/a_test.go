package interfaceconsumer

type Faked interface{ Fake() }

type fake struct{}

func (fake) Fake() {}
