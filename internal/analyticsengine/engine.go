package analyticsengine

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

var ErrInvalidDataset = errors.New("invalid telecom analytics dataset")

type Site struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	CapacityMbps float64 `json:"capacityMbps"`
	Subscribers  int     `json:"subscribers"`
}

type Measurement struct {
	SiteID   string    `json:"siteId"`
	At       time.Time `json:"at"`
	UsedMbps float64   `json:"usedMbps"`
}

type SLAWindow struct {
	ID                        string        `json:"id"`
	SiteID                    string        `json:"siteId"`
	StartsAt                  time.Time     `json:"startsAt"`
	EndsAt                    time.Time     `json:"endsAt"`
	Downtime                  time.Duration `json:"downtime"`
	TargetAvailabilityPercent float64       `json:"targetAvailabilityPercent"`
}

type Incident struct {
	ID              string `json:"id"`
	SiteID          string `json:"siteId"`
	Severity        string `json:"severity"`
	DurationMinutes int    `json:"durationMinutes"`
	Resolved        bool   `json:"resolved"`
}

type Dataset struct {
	Sites        []Site        `json:"sites"`
	Measurements []Measurement `json:"measurements"`
	SLAWindows   []SLAWindow   `json:"slaWindows"`
	Incidents    []Incident    `json:"incidents"`
}

type TrendPoint struct {
	At                 time.Time `json:"at"`
	UsedMbps           float64   `json:"usedMbps"`
	UtilizationPercent float64   `json:"utilizationPercent"`
}

type SiteTrend struct {
	SiteID                   string       `json:"siteId"`
	Points                   []TrendPoint `json:"points"`
	FirstUtilizationPercent  float64      `json:"firstUtilizationPercent"`
	LatestUtilizationPercent float64      `json:"latestUtilizationPercent"`
	ChangePercentagePoints   float64      `json:"changePercentagePoints"`
	Direction                string       `json:"direction"`
}

type Dashboard struct {
	GeneratedAt              time.Time   `json:"generatedAt"`
	SiteCount                int         `json:"siteCount"`
	UtilizationPercent       float64     `json:"utilizationPercent"`
	SLAAvailabilityPercent   float64     `json:"slaAvailabilityPercent"`
	SLACompliancePercent     float64     `json:"slaCompliancePercent"`
	SLAWindows               int         `json:"slaWindows"`
	CompliantSLAWindows      int         `json:"compliantSlaWindows"`
	IncidentCount            int         `json:"incidentCount"`
	OpenIncidents            int         `json:"openIncidents"`
	IncidentRatePer1000Users float64     `json:"incidentRatePer1000Subscribers"`
	NetworkTrends            []SiteTrend `json:"networkTrends"`
}

var severities = map[string]bool{"low": true, "medium": true, "high": true, "critical": true}

func Analyze(data Dataset, now time.Time) (Dashboard, error) {
	sites := make(map[string]Site, len(data.Sites))
	totalSubscribers := 0
	for _, site := range data.Sites {
		if site.ID == "" || site.Name == "" || site.CapacityMbps <= 0 ||
			math.IsNaN(site.CapacityMbps) || math.IsInf(site.CapacityMbps, 0) || site.Subscribers < 0 {
			return Dashboard{}, fmt.Errorf("%w: site %q has missing or invalid fields", ErrInvalidDataset, site.ID)
		}
		if _, exists := sites[site.ID]; exists {
			return Dashboard{}, fmt.Errorf("%w: duplicate site %q", ErrInvalidDataset, site.ID)
		}
		sites[site.ID] = site
		totalSubscribers += site.Subscribers
	}

	measurementsBySite := make(map[string][]Measurement, len(sites))
	seenMeasurements := make(map[string]bool, len(data.Measurements))
	for _, measurement := range data.Measurements {
		_, exists := sites[measurement.SiteID]
		if !exists {
			return Dashboard{}, fmt.Errorf("%w: measurement references unknown site %q", ErrInvalidDataset, measurement.SiteID)
		}
		if measurement.At.IsZero() || measurement.UsedMbps < 0 ||
			math.IsNaN(measurement.UsedMbps) || math.IsInf(measurement.UsedMbps, 0) {
			return Dashboard{}, fmt.Errorf("%w: measurement for site %q has invalid values", ErrInvalidDataset, measurement.SiteID)
		}
		key := measurement.SiteID + "\x00" + measurement.At.UTC().Format(time.RFC3339Nano)
		if seenMeasurements[key] {
			return Dashboard{}, fmt.Errorf("%w: duplicate measurement for site %q", ErrInvalidDataset, measurement.SiteID)
		}
		seenMeasurements[key] = true
		measurementsBySite[measurement.SiteID] = append(measurementsBySite[measurement.SiteID], measurement)
	}

	dashboard := Dashboard{
		GeneratedAt:   now.UTC(),
		SiteCount:     len(sites),
		NetworkTrends: make([]SiteTrend, 0, len(sites)),
	}
	var currentCapacity, currentUsage float64
	for siteID, site := range sites {
		measurements := measurementsBySite[siteID]
		if len(measurements) == 0 {
			continue
		}
		sort.Slice(measurements, func(i, j int) bool {
			return measurements[i].At.Before(measurements[j].At)
		})
		trend := SiteTrend{SiteID: siteID, Points: make([]TrendPoint, 0, len(measurements))}
		for _, measurement := range measurements {
			utilization := measurement.UsedMbps / site.CapacityMbps * 100
			trend.Points = append(trend.Points, TrendPoint{
				At: measurement.At.UTC(), UsedMbps: measurement.UsedMbps, UtilizationPercent: utilization,
			})
		}
		trend.FirstUtilizationPercent = trend.Points[0].UtilizationPercent
		trend.LatestUtilizationPercent = trend.Points[len(trend.Points)-1].UtilizationPercent
		trend.ChangePercentagePoints = trend.LatestUtilizationPercent - trend.FirstUtilizationPercent
		switch {
		case trend.ChangePercentagePoints > 0.000001:
			trend.Direction = "rising"
		case trend.ChangePercentagePoints < -0.000001:
			trend.Direction = "falling"
		default:
			trend.Direction = "stable"
		}
		latest := measurements[len(measurements)-1]
		currentCapacity += site.CapacityMbps
		currentUsage += latest.UsedMbps
		dashboard.NetworkTrends = append(dashboard.NetworkTrends, trend)
	}
	if currentCapacity > 0 {
		dashboard.UtilizationPercent = currentUsage / currentCapacity * 100
	}
	sort.Slice(dashboard.NetworkTrends, func(i, j int) bool {
		return dashboard.NetworkTrends[i].SiteID < dashboard.NetworkTrends[j].SiteID
	})

	var totalWindowSeconds, downtimeSeconds float64
	seenWindows := make(map[string]bool, len(data.SLAWindows))
	for _, window := range data.SLAWindows {
		if _, exists := sites[window.SiteID]; !exists {
			return Dashboard{}, fmt.Errorf("%w: SLA window %q references unknown site %q", ErrInvalidDataset, window.ID, window.SiteID)
		}
		duration := window.EndsAt.Sub(window.StartsAt)
		if window.ID == "" || window.StartsAt.IsZero() || duration <= 0 || window.Downtime < 0 ||
			window.Downtime > duration || window.TargetAvailabilityPercent < 0 || window.TargetAvailabilityPercent > 100 ||
			math.IsNaN(window.TargetAvailabilityPercent) || math.IsInf(window.TargetAvailabilityPercent, 0) {
			return Dashboard{}, fmt.Errorf("%w: SLA window %q has invalid bounds or target", ErrInvalidDataset, window.ID)
		}
		if seenWindows[window.ID] {
			return Dashboard{}, fmt.Errorf("%w: duplicate SLA window %q", ErrInvalidDataset, window.ID)
		}
		seenWindows[window.ID] = true
		availability := (1 - float64(window.Downtime)/float64(duration)) * 100
		dashboard.SLAWindows++
		if availability >= window.TargetAvailabilityPercent {
			dashboard.CompliantSLAWindows++
		}
		totalWindowSeconds += duration.Seconds()
		downtimeSeconds += window.Downtime.Seconds()
	}
	if totalWindowSeconds > 0 {
		dashboard.SLAAvailabilityPercent = (1 - downtimeSeconds/totalWindowSeconds) * 100
		dashboard.SLACompliancePercent = float64(dashboard.CompliantSLAWindows) / float64(dashboard.SLAWindows) * 100
	}

	seenIncidents := make(map[string]bool, len(data.Incidents))
	for _, incident := range data.Incidents {
		if incident.ID == "" || !severities[incident.Severity] || incident.DurationMinutes < 0 {
			return Dashboard{}, fmt.Errorf("%w: incident %q has missing or invalid fields", ErrInvalidDataset, incident.ID)
		}
		if _, exists := sites[incident.SiteID]; !exists {
			return Dashboard{}, fmt.Errorf("%w: incident %q references unknown site %q", ErrInvalidDataset, incident.ID, incident.SiteID)
		}
		if seenIncidents[incident.ID] {
			return Dashboard{}, fmt.Errorf("%w: duplicate incident %q", ErrInvalidDataset, incident.ID)
		}
		seenIncidents[incident.ID] = true
		dashboard.IncidentCount++
		if !incident.Resolved {
			dashboard.OpenIncidents++
		}
	}
	if totalSubscribers > 0 {
		dashboard.IncidentRatePer1000Users = float64(dashboard.IncidentCount) / float64(totalSubscribers) * 1000
	}
	return dashboard, nil
}

func SampleDataset() Dataset {
	base := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	return Dataset{
		Sites: []Site{
			{ID: "north", Name: "Northern Region", CapacityMbps: 1000, Subscribers: 25000},
			{ID: "south", Name: "Southern Region", CapacityMbps: 500, Subscribers: 12000},
		},
		Measurements: []Measurement{
			{SiteID: "north", At: base, UsedMbps: 610},
			{SiteID: "north", At: base.Add(6 * time.Hour), UsedMbps: 720},
			{SiteID: "north", At: base.Add(12 * time.Hour), UsedMbps: 760},
			{SiteID: "south", At: base, UsedMbps: 280},
			{SiteID: "south", At: base.Add(6 * time.Hour), UsedMbps: 310},
			{SiteID: "south", At: base.Add(12 * time.Hour), UsedMbps: 300},
		},
		SLAWindows: []SLAWindow{
			{ID: "north-day", SiteID: "north", StartsAt: base, EndsAt: base.Add(24 * time.Hour), Downtime: time.Minute, TargetAvailabilityPercent: 99.9},
			{ID: "south-day", SiteID: "south", StartsAt: base, EndsAt: base.Add(24 * time.Hour), Downtime: 2 * time.Minute, TargetAvailabilityPercent: 99.9},
		},
		Incidents: []Incident{
			{ID: "net-221", SiteID: "north", Severity: "medium", DurationMinutes: 12, Resolved: true},
			{ID: "net-222", SiteID: "south", Severity: "high", DurationMinutes: 8},
		},
	}
}
