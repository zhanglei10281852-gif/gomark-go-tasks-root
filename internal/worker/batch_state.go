package worker

import "context"

type batchState struct {
	active map[context.Context]struct{}
}

func newBatchState() *batchState {
	return &batchState{active: make(map[context.Context]struct{})}
}

func (s *batchState) enter(ctx context.Context) {
	s.active[ctx] = struct{}{}
}

func (s *batchState) leave(ctx context.Context) {
	delete(s.active, ctx)
}
