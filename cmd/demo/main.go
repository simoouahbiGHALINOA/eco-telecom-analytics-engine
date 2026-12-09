package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-telecom-analytics-engine/internal/analyticsengine"
)

func main() {
	data := analyticsengine.SampleDataset()
	result, err := analyticsengine.Analyze(data, data.Measurements[0].At)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Network utilization: %.1f%% across %d sites\n", result.UtilizationPercent, result.SiteCount)
	fmt.Printf("SLA availability: %.4f%%; compliant windows: %.1f%%\n", result.SLAAvailabilityPercent, result.SLACompliancePercent)
	fmt.Printf("Incidents: %d total, %d open; %.3f per 1,000 subscribers\n", result.IncidentCount, result.OpenIncidents, result.IncidentRatePer1000Users)
	for _, trend := range result.NetworkTrends {
		fmt.Printf("Network trend %s: %s (%+.1f percentage points)\n", trend.SiteID, trend.Direction, trend.ChangePercentagePoints)
	}
}
