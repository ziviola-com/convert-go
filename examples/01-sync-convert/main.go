package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/ziviola-com/convert-go/convert"
)

func main() {
	client, err := convert.NewClient() // reads ZIVIOLA_CONVERT_API_KEY
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pdf, err := client.Convert(ctx, "document.docx", nil)
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile("output.pdf", pdf, 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Saved output.pdf (%d bytes)\n", len(pdf))
}
