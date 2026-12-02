package graph

import "errors"

var errCycle = errors.New("cycle")

func AddEdge(from, to int) error { return errCycle }

func IngestBatch(id int) error { return errCycle }

func Link(id int) error { return errCycle }
