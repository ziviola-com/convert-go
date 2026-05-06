package main

import (
	"context"
	"fmt"
	"log"

	"github.com/ziviola-com/convert-go/convert"
)

func main() {
	client, err := convert.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	job, err := client.CreateJob(ctx)
	if err != nil {
		log.Fatal(err)
	}
	job.AttachFile("document.docx")

	handle, err := job.Start(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Job started: %s\n", handle.JobID)

	result, err := handle.Wait(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Job completed: %v\n", result["status"])
}
