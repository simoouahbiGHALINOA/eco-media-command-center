package commandcenter

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var ErrInvalidDataset = errors.New("invalid media command-center dataset")

type Program struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Channel         string    `json:"channel"`
	Status          string    `json:"status"`
	StartsAt        time.Time `json:"startsAt"`
	DurationMinutes int       `json:"durationMinutes"`
}

type Asset struct {
	ID        string `json:"id"`
	ProgramID string `json:"programId"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	Required  bool   `json:"required"`
}

type Incident struct {
	ID        string `json:"id"`
	ProgramID string `json:"programId"`
	Severity  string `json:"severity"`
	Summary   string `json:"summary"`
	Resolved  bool   `json:"resolved"`
}

type ReleaseSlot struct {
	ID              string    `json:"id"`
	Channel         string    `json:"channel"`
	StartsAt        time.Time `json:"startsAt"`
	EndsAt          time.Time `json:"endsAt"`
	CapacityMinutes int       `json:"capacityMinutes"`
}

type Dataset struct {
	Programs  []Program     `json:"programs"`
	Assets    []Asset       `json:"assets"`
	Incidents []Incident    `json:"incidents"`
	Slots     []ReleaseSlot `json:"releaseSlots"`
}

type AssetReadiness struct {
	ProgramID      string `json:"programId"`
	RequiredAssets int    `json:"requiredAssets"`
	ReadyAssets    int    `json:"readyAssets"`
	Ready          bool   `json:"ready"`
}

type IncidentSummary struct {
	Open     int `json:"open"`
	Critical int `json:"critical"`
}

type ReleaseCapacity struct {
	SlotID           string  `json:"slotId"`
	Channel          string  `json:"channel"`
	CapacityMinutes  int     `json:"capacityMinutes"`
	PlannedMinutes   int     `json:"plannedMinutes"`
	RemainingMinutes int     `json:"remainingMinutes"`
	Utilization      float64 `json:"utilizationPercent"`
}

type Dashboard struct {
	GeneratedAt      time.Time         `json:"generatedAt"`
	ProgramCount     int               `json:"programCount"`
	ProgramsByStatus map[string]int    `json:"programsByStatus"`
	AssetReadiness   []AssetReadiness  `json:"assetReadiness"`
	Incidents        IncidentSummary   `json:"incidents"`
	ReleaseCapacity  []ReleaseCapacity `json:"releaseCapacity"`
}

var programStatuses = map[string]bool{"planned": true, "scheduled": true, "released": true, "cancelled": true}
var assetStatuses = map[string]bool{"ready": true, "in_review": true, "missing": true, "blocked": true}
var incidentSeverities = map[string]bool{"low": true, "medium": true, "high": true, "critical": true}

func Analyze(data Dataset, now time.Time) (Dashboard, error) {
	programs := make(map[string]Program, len(data.Programs))
	for _, p := range data.Programs {
		if p.ID == "" || p.Title == "" || p.Channel == "" || !programStatuses[p.Status] ||
			p.StartsAt.IsZero() || p.DurationMinutes <= 0 {
			return Dashboard{}, fmt.Errorf("%w: program %q has missing or invalid fields", ErrInvalidDataset, p.ID)
		}
		if _, exists := programs[p.ID]; exists {
			return Dashboard{}, fmt.Errorf("%w: duplicate program %q", ErrInvalidDataset, p.ID)
		}
		programs[p.ID] = p
	}

	assetsByProgram := make(map[string][]Asset)
	seenAssets := make(map[string]bool, len(data.Assets))
	for _, asset := range data.Assets {
		if asset.ID == "" || asset.Kind == "" || !assetStatuses[asset.Status] {
			return Dashboard{}, fmt.Errorf("%w: asset %q has missing or invalid fields", ErrInvalidDataset, asset.ID)
		}
		if _, exists := programs[asset.ProgramID]; !exists {
			return Dashboard{}, fmt.Errorf("%w: asset %q references unknown program %q", ErrInvalidDataset, asset.ID, asset.ProgramID)
		}
		if seenAssets[asset.ID] {
			return Dashboard{}, fmt.Errorf("%w: duplicate asset %q", ErrInvalidDataset, asset.ID)
		}
		seenAssets[asset.ID] = true
		assetsByProgram[asset.ProgramID] = append(assetsByProgram[asset.ProgramID], asset)
	}

	dashboard := Dashboard{
		GeneratedAt:      now.UTC(),
		ProgramCount:     len(programs),
		ProgramsByStatus: make(map[string]int),
		AssetReadiness:   make([]AssetReadiness, 0, len(programs)),
		ReleaseCapacity:  make([]ReleaseCapacity, 0, len(data.Slots)),
	}
	for status := range programStatuses {
		dashboard.ProgramsByStatus[status] = 0
	}
	for _, program := range data.Programs {
		dashboard.ProgramsByStatus[program.Status]++
		required, ready := 0, 0
		for _, asset := range assetsByProgram[program.ID] {
			if asset.Required {
				required++
				if asset.Status == "ready" {
					ready++
				}
			}
		}
		dashboard.AssetReadiness = append(dashboard.AssetReadiness, AssetReadiness{
			ProgramID: program.ID, RequiredAssets: required, ReadyAssets: ready, Ready: required > 0 && ready == required,
		})
	}
	sort.Slice(dashboard.AssetReadiness, func(i, j int) bool {
		return dashboard.AssetReadiness[i].ProgramID < dashboard.AssetReadiness[j].ProgramID
	})

	seenIncidents := make(map[string]bool, len(data.Incidents))
	for _, incident := range data.Incidents {
		if incident.ID == "" || !incidentSeverities[incident.Severity] {
			return Dashboard{}, fmt.Errorf("%w: incident %q has missing or invalid fields", ErrInvalidDataset, incident.ID)
		}
		if _, exists := programs[incident.ProgramID]; !exists {
			return Dashboard{}, fmt.Errorf("%w: incident %q references unknown program %q", ErrInvalidDataset, incident.ID, incident.ProgramID)
		}
		if seenIncidents[incident.ID] {
			return Dashboard{}, fmt.Errorf("%w: duplicate incident %q", ErrInvalidDataset, incident.ID)
		}
		seenIncidents[incident.ID] = true
		if !incident.Resolved {
			dashboard.Incidents.Open++
			if incident.Severity == "critical" {
				dashboard.Incidents.Critical++
			}
		}
	}

	seenSlots := make(map[string]bool, len(data.Slots))
	for _, slot := range data.Slots {
		if slot.ID == "" || slot.Channel == "" || slot.StartsAt.IsZero() || !slot.EndsAt.After(slot.StartsAt) ||
			slot.CapacityMinutes <= 0 || slot.CapacityMinutes > int(slot.EndsAt.Sub(slot.StartsAt).Minutes()) {
			return Dashboard{}, fmt.Errorf("%w: release slot %q has invalid bounds or capacity", ErrInvalidDataset, slot.ID)
		}
		if seenSlots[slot.ID] {
			return Dashboard{}, fmt.Errorf("%w: duplicate release slot %q", ErrInvalidDataset, slot.ID)
		}
		seenSlots[slot.ID] = true
		planned := 0
		for _, program := range data.Programs {
			if program.Channel == slot.Channel && (program.Status == "scheduled" || program.Status == "released") &&
				!program.StartsAt.Before(slot.StartsAt) && program.StartsAt.Before(slot.EndsAt) {
				planned += program.DurationMinutes
			}
		}
		utilization := float64(planned) / float64(slot.CapacityMinutes) * 100
		dashboard.ReleaseCapacity = append(dashboard.ReleaseCapacity, ReleaseCapacity{
			SlotID: slot.ID, Channel: slot.Channel, CapacityMinutes: slot.CapacityMinutes,
			PlannedMinutes: planned, RemainingMinutes: slot.CapacityMinutes - planned, Utilization: utilization,
		})
	}
	sort.Slice(dashboard.ReleaseCapacity, func(i, j int) bool {
		return dashboard.ReleaseCapacity[i].SlotID < dashboard.ReleaseCapacity[j].SlotID
	})
	return dashboard, nil
}

func SampleDataset() Dataset {
	base := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	return Dataset{
		Programs: []Program{
			{ID: "morning-news", Title: "Morning News", Channel: "eco-one", Status: "scheduled", StartsAt: base.Add(30 * time.Minute), DurationMinutes: 45},
			{ID: "wildlife-special", Title: "Wildlife Special", Channel: "eco-one", Status: "planned", StartsAt: base.Add(2 * time.Hour), DurationMinutes: 60},
			{ID: "culture-live", Title: "Culture Live", Channel: "eco-two", Status: "scheduled", StartsAt: base.Add(time.Hour), DurationMinutes: 60},
		},
		Assets: []Asset{
			{ID: "news-master", ProgramID: "morning-news", Kind: "video_master", Status: "ready", Required: true},
			{ID: "news-captions", ProgramID: "morning-news", Kind: "captions", Status: "ready", Required: true},
			{ID: "culture-master", ProgramID: "culture-live", Kind: "video_master", Status: "ready", Required: true},
			{ID: "culture-artwork", ProgramID: "culture-live", Kind: "artwork", Status: "in_review", Required: true},
		},
		Incidents: []Incident{
			{ID: "qc-104", ProgramID: "culture-live", Severity: "high", Summary: "Caption timing needs review"},
			{ID: "qc-088", ProgramID: "morning-news", Severity: "critical", Summary: "Audio channel mismatch", Resolved: true},
		},
		Slots: []ReleaseSlot{
			{ID: "slot-one", Channel: "eco-one", StartsAt: base, EndsAt: base.Add(2 * time.Hour), CapacityMinutes: 120},
			{ID: "slot-two", Channel: "eco-two", StartsAt: base, EndsAt: base.Add(2 * time.Hour), CapacityMinutes: 120},
		},
	}
}
