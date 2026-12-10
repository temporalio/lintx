package ctorgo

import "context"

type Worker struct{ cancel context.CancelFunc }

func NewWorker(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go poll(ctx)
	go func() { <-ctx.Done() }()
	return worker
}

func NewWorkerWithContext(ctx context.Context, cancel context.CancelFunc) *Worker {
	worker := &Worker{cancel: cancel}
	go poll(ctx)
	return worker
}

func (w *Worker) Stop() { w.cancel() }

func NewWorkerWithUnrelatedContext(parent context.Context) *Worker {
	_, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go poll(parent) // want "NewWorkerWithUnrelatedContext starts a goroutine"
	return worker
}
