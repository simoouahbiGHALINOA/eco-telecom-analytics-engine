package analyticsengine

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAnalyzeComputesUtilizationSLAIncidentsAndTrends(t *testing.T) {
	data := SampleDataset()
	dashboard, err := Analyze(data, time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.SiteCount != 2 || math.Abs(dashboard.UtilizationPercent-70.6666667) > 0.0001 {
		t.Fatalf("unexpected utilization: %#v", dashboard)
	}
	if dashboard.SLAWindows != 2 || dashboard.CompliantSLAWindows != 1 ||
		math.Abs(dashboard.SLAAvailabilityPercent-99.8958333) > 0.0001 ||
		math.Abs(dashboard.SLACompliancePercent-50) > 0.0001 {
		t.Fatalf("unexpected SLA metrics: %#v", dashboard)
	}
	if dashboard.IncidentCount != 2 || dashboard.OpenIncidents != 1 ||
		math.Abs(dashboard.IncidentRatePer1000Users-2.0/37.0) > 0.0001 {
		t.Fatalf("unexpected incident metrics: %#v", dashboard)
	}
	if dashboard.NetworkTrends[0].SiteID != "north" || dashboard.NetworkTrends[0].Direction != "rising" ||
		math.Abs(dashboard.NetworkTrends[0].ChangePercentagePoints-15) > 0.0001 {
		t.Fatalf("unexpected network trend: %#v", dashboard.NetworkTrends[0])
	}
}

func TestAnalyzeRejectsInvalidSLAWindow(t *testing.T) {
	data := SampleDataset()
	data.SLAWindows[0].Downtime = 25 * time.Hour
	_, err := Analyze(data, time.Now())
	if !errors.Is(err, ErrInvalidDataset) {
		t.Fatalf("Analyze() error = %v, want invalid dataset", err)
	}
}

func TestAnalyticsHandlerReturnsJSONAndRejectsOtherMethods(t *testing.T) {
	clock := func() time.Time { return time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC) }
	handler := NewHandler(SampleDataset(), clock)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/analytics", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("analytics status = %d, want %d", response.Code, http.StatusOK)
	}
	var dashboard Dashboard
	if err := json.Unmarshal(response.Body.Bytes(), &dashboard); err != nil {
		t.Fatalf("decode analytics: %v", err)
	}
	if dashboard.SiteCount != 2 || dashboard.GeneratedAt != clock() {
		t.Fatalf("unexpected analytics response: %#v", dashboard)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/analytics", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
