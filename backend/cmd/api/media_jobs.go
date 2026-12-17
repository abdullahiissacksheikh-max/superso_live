package main

import "context"

func startMediaJobs(ctx context.Context, jobs ...func(context.Context)) []<-chan struct{} {
	finished := make([]<-chan struct{}, 0, len(jobs))
	for _, job := range jobs {
		done := make(chan struct{})
		finished = append(finished, done)
		go func(run func(context.Context)) { defer close(done); run(ctx) }(job)
	}
	return finished
}

func waitMediaJobs(ctx context.Context, jobs []<-chan struct{}) error {
	for _, done := range jobs {
		select {
		case <-done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
