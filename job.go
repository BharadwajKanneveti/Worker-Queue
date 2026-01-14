package main

import (
	"fmt"
	"time"
)

type Job struct {
	ID      int
	Message string
}

func (j Job) Process(workerID int) {
	fmt.Printf("Worker #%d processing Job #%d: %s\n",
		workerID, j.ID, j.Message)

	time.Sleep(1 * time.Second)

	if j.ID%7 == 0 {
		fmt.Printf("Job #%d failed: simulated error\n", j.ID)
		return
	}

	fmt.Printf("Worker #%d finished Job #%d\n",
		workerID, j.ID)
}
