package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-media-command-center/internal/commandcenter"
)

func main() {
	data := commandcenter.SampleDataset()
	result, err := commandcenter.Analyze(data, data.Programs[0].StartsAt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Programming inventory: %d programs (%d scheduled)\n", result.ProgramCount, result.ProgramsByStatus["scheduled"])
	fmt.Printf("Open incidents: %d (%d critical)\n", result.Incidents.Open, result.Incidents.Critical)
	for _, slot := range result.ReleaseCapacity {
		fmt.Printf("Release capacity %s/%s: %d of %d minutes (%.1f%%)\n", slot.Channel, slot.SlotID, slot.PlannedMinutes, slot.CapacityMinutes, slot.Utilization)
	}
}
