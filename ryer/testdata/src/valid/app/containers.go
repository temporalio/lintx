package app

import (
	"encoding/json"
	"net/http"
)

type SliceRequest struct {
	Name string `json:"name"`
}

type WrappedRequest struct {
	Name string `json:"name"`
}

type GenericSentRequest struct {
	Name string `json:"name"`
}

type GenericDecodedRequest struct{ Name string } // want "GenericDecodedRequest should validate itself"

type Envelope struct {
	Requests map[string][1]*WrappedRequest
}

type RequestList []SliceRequest

func sendContainers() {
	_, _ = json.Marshal(RequestList{})
	_, _ = json.Marshal(&Envelope{})
	_, _ = encode(GenericSentRequest{})
}

func encode[T any](value T) ([]byte, error) {
	return json.Marshal(value)
}

func readContainer(r *http.Request) {
	_, _ = decode[[]*GenericDecodedRequest](r)
}

type ReceivedRequest struct { // want "ReceivedRequest should validate itself"
	Name string `json:"name"`
}

type IgnoredRequest struct { // want "IgnoredRequest should validate itself"
	Name string `json:"name"`
}

func readAndSendContainer(data []byte) {
	type batch struct {
		Items   []ReceivedRequest
		Ignored IgnoredRequest `json:"-"`
	}
	var b batch
	_ = json.Unmarshal(data, &b)
	_, _ = json.Marshal(b)
}
