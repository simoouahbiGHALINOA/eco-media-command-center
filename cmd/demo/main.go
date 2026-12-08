package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-media-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "publication", Priority: 5},
		{ID: "secondary", Action: "publication", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Media production: %v\n", result.Accepted)
}
