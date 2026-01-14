package main

import (
	"context"
	"fmt"
)

type Worker struct {
	ID       int
	JobQueue <-chan Job
	Context  context.Context
}

func (w *Worker) Start() {

	go func() {
		fmt.Printf("Worker #%d started\n", w.ID)
		for {
			select {
			case <-w.Context.Done():
				fmt.Printf("Worker #%d stopping...\n", w.ID)
				return
			case job, ok := <-w.JobQueue:
				if !ok {
					fmt.Printf("Worker #%d: job queue closed\n", w.ID)
					return
				}
				job.Process(w.ID)
			}
		}
	}()
}
