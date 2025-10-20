package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestNewGopherNet(t *testing.T) {
	config := Config{
		GopherNetName:   "test-gophernet",
		GopherNetType:   "data",
		Description:     "Test GopherNet",
		OperatorAddress: "gopher1test",
		ServiceEndpoint: "http://localhost:8080",
		ServicePort:     8080,
	}

	gn := NewGopherNet(config)

	if gn == nil {
		t.Fatal("Expected GopherNet to be created")
	}

	if gn.config.GopherNetName != "test-gophernet" {
		t.Errorf("Expected name to be test-gophernet, got %s", gn.config.GopherNetName)
	}

	if gn.config.GopherNetType != "data" {
		t.Errorf("Expected type to be data, got %s", gn.config.GopherNetType)
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{time.Hour * 25, "1d 1h 0m"},
		{time.Hour*3 + time.Minute*30, "3h 30m"},
		{time.Minute * 45, "45m"},
	}

	for _, test := range tests {
		result := formatDuration(test.duration)
		if result != test.expected {
			t.Errorf("formatDuration(%v) = %s; want %s", test.duration, result, test.expected)
		}
	}
}

func TestGetMainMetricLabel(t *testing.T) {
	if label := getMainMetricLabel("data"); label != "Data Rows Processed" {
		t.Errorf("Expected 'Data Rows Processed', got %s", label)
	}

	if label := getMainMetricLabel("application"); label != "Active Users" {
		t.Errorf("Expected 'Active Users', got %s", label)
	}
}

func TestGetProposalID(t *testing.T) {
	if id := getProposalID(""); id != "Not yet submitted" {
		t.Errorf("Expected 'Not yet submitted', got %s", id)
	}

	if id := getProposalID("123"); id != "123" {
		t.Errorf("Expected '123', got %s", id)
	}
}

func TestAPIHandlers(t *testing.T) {
	config := Config{
		GopherNetName:   "test-gophernet",
		GopherNetType:   "data",
		Description:     "Test GopherNet",
		OperatorAddress: "gopher1test",
		ServiceEndpoint: "http://localhost:8080",
		ServicePort:     8080,
	}

	gn := NewGopherNet(config)
	gn.echo = echo.New()

	// Test health endpoint
	t.Run("Health", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		rec := httptest.NewRecorder()
		c := gn.echo.NewContext(req, rec)

		if err := gn.handleHealth(c); err != nil {
			t.Errorf("handleHealth() error = %v", err)
		}

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rec.Code)
		}
	})

	// Test stats endpoint
	t.Run("Stats", func(t *testing.T) {
		gn.updateStats()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/stats", nil)
		rec := httptest.NewRecorder()
		c := gn.echo.NewContext(req, rec)

		if err := gn.handleStats(c); err != nil {
			t.Errorf("handleStats() error = %v", err)
		}

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rec.Code)
		}
	})

	// Test info endpoint
	t.Run("Info", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/info", nil)
		rec := httptest.NewRecorder()
		c := gn.echo.NewContext(req, rec)

		if err := gn.handleInfo(c); err != nil {
			t.Errorf("handleInfo() error = %v", err)
		}

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rec.Code)
		}
	})
}

func TestDataProviderService(t *testing.T) {
	config := Config{
		GopherNetName:   "test-data-provider",
		GopherNetType:   "data",
		Description:     "Test Data Provider",
		OperatorAddress: "gopher1test",
		MaxWorkers:      2,
	}

	gn := NewGopherNet(config)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go gn.runDataProvider(ctx)

	// Let it run for a bit
	time.Sleep(1 * time.Second)

	// Check that workers are running
	if gn.stats.DataSources != 2 {
		t.Errorf("Expected 2 data sources, got %d", gn.stats.DataSources)
	}
}

func TestApplicationService(t *testing.T) {
	config := Config{
		GopherNetName:   "test-application",
		GopherNetType:   "application",
		Description:     "Test Application",
		OperatorAddress: "gopher1test",
	}

	gn := NewGopherNet(config)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go gn.runApplication(ctx)

	// Let it run for a bit
	time.Sleep(1 * time.Second)

	// Application should be running
	if gn.stats.Status != "" && gn.stats.Status != "active" {
		t.Errorf("Expected status to be active, got %s", gn.stats.Status)
	}
}
