package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	workerCount := 4
	queueSize := 10
	fmt.Println("Starting dispatcher...")
	dispatcher := NewDispatcher(workerCount, queueSize)
	dispatcher.Start()

	totalJobs := 20

	start := time.Now() // start timer

	// Launch job submission goroutine
	go func() {
		for i := 1; i <= totalJobs; i++ {
			job := Job{
				ID:      i,
				Message: fmt.Sprintf("Job number %d", i),
			}
			fmt.Printf("Submitting Job #%d\n", job.ID)
			dispatcher.Submit(job)
			time.Sleep(500 * time.Millisecond) // simulate delay
		}
	}()

	// Wait for OS signal to shut down
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	// Graceful shutdown
	fmt.Println("\nShutting down gracefully...")
	dispatcher.Stop()

	// Measure elapsed time
	elapsed := time.Since(start)
	fmt.Printf("Processed %d jobs in %s\n", totalJobs, elapsed)

}
