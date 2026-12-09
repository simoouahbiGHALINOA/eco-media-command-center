package commandcenter

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAnalyzeSummarizesProgrammingReadinessIncidentsAndCapacity(t *testing.T) {
	data := SampleDataset()
	dashboard, err := Analyze(data, time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.ProgramCount != 3 || dashboard.ProgramsByStatus["scheduled"] != 2 {
		t.Fatalf("unexpected programming inventory: %#v", dashboard)
	}
	if dashboard.AssetReadiness[0].ProgramID != "culture-live" || dashboard.AssetReadiness[0].Ready {
		t.Fatalf("culture-live should not be release-ready: %#v", dashboard.AssetReadiness[0])
	}
	if dashboard.AssetReadiness[1].ProgramID != "morning-news" || !dashboard.AssetReadiness[1].Ready {
		t.Fatalf("morning-news should be release-ready: %#v", dashboard.AssetReadiness[1])
	}
	if dashboard.Incidents.Open != 1 || dashboard.Incidents.Critical != 0 {
		t.Fatalf("unexpected open-incident summary: %#v", dashboard.Incidents)
	}
	if dashboard.ReleaseCapacity[0].SlotID != "slot-one" || dashboard.ReleaseCapacity[0].PlannedMinutes != 45 ||
		dashboard.ReleaseCapacity[0].RemainingMinutes != 75 {
		t.Fatalf("unexpected release capacity: %#v", dashboard.ReleaseCapacity[0])
	}
}

func TestAnalyzeRejectsUnknownAssetProgram(t *testing.T) {
	data := SampleDataset()
	data.Assets = append(data.Assets, Asset{ID: "orphan", ProgramID: "missing", Kind: "video", Status: "ready"})
	_, err := Analyze(data, time.Now())
	if !errors.Is(err, ErrInvalidDataset) {
		t.Fatalf("Analyze() error = %v, want invalid dataset", err)
	}
}

func TestDashboardHandlerReturnsJSONAndRejectsOtherMethods(t *testing.T) {
	clock := func() time.Time { return time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC) }
	handler := NewHandler(SampleDataset(), clock)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/dashboard", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d, want %d", response.Code, http.StatusOK)
	}
	var dashboard Dashboard
	if err := json.Unmarshal(response.Body.Bytes(), &dashboard); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if dashboard.ProgramCount != 3 || dashboard.GeneratedAt != clock() {
		t.Fatalf("unexpected dashboard response: %#v", dashboard)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/dashboard", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
