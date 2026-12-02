package svc

type MockStore struct{} // want `mock MockStore belongs in the shared mock package`

type Mock struct{} // want `mock Mock belongs in the shared mock package`

type Mock2 struct{} // want `mock Mock2 belongs in the shared mock package`

type Mockingbird struct{}

type Store struct{}
