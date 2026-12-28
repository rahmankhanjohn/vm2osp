package openstack

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewMetricsExporter(t *testing.T) {
	e := NewMetricsExporter()
	if e == nil {
		t.Fatal("expected non-nil MetricsExporter")
	}
}

func TestRecordVMLatency(t *testing.T) {
	e := NewMetricsExporter()
	latency := 5 * time.Second

	e.RecordVMLatency(latency)

	if e.VMLatency != latency {
		t.Errorf("expected latency %v, got %v", latency, e.VMLatency)
	}
	if e.VMMigrationCount != 1 {
		t.Errorf("expected MigrationCount=1, got %d", e.VMMigrationCount)
	}
}

func TestRecordVMError(t *testing.T) {
	e := NewMetricsExporter()

	e.RecordVMError()

	if e.VMErrorCount != 1 {
		t.Errorf("expected ErrorCount=1, got %d", e.VMErrorCount)
	}
}

func TestRecordStorageMetrics(t *testing.T) {
	e := NewMetricsExporter()

	e.RecordStorageMetrics(1024, 2048)
	e.RecordStorageMetrics(512, 1024)

	if e.StorageReadBytes != 1536 {
		t.Errorf("expected ReadBytes=1536, got %d", e.StorageReadBytes)
	}
	if e.StorageWriteBytes != 3072 {
		t.Errorf("expected WriteBytes=3072, got %d", e.StorageWriteBytes)
	}
}

func TestRecordMigration(t *testing.T) {
	e := NewMetricsExporter()
	duration := 10 * time.Second

	e.RecordMigration(true, duration)
	e.RecordMigration(false, 0)

	if e.MigrationsCompleted != 1 {
		t.Errorf("expected Completed=1, got %d", e.MigrationsCompleted)
	}
	if e.MigrationsFailed != 1 {
		t.Errorf("expected Failed=1, got %d", e.MigrationsFailed)
	}
	if e.AvgMigrationTime != duration {
		t.Errorf("expected AvgMigrationTime=%v, got %v", duration, e.AvgMigrationTime)
	}
}

func TestExportToJSON(t *testing.T) {
	e := NewMetricsExporter()
	e.RecordVMLatency(5 * time.Second)
	e.RecordMigration(true, 10*time.Second)

	data, err := e.ExportToJSON()
	if err != nil {
		t.Fatalf("ExportToJSON failed: %v", err)
	}

	var metrics []PrometheusResponseFormat
	if err := json.Unmarshal(data, &metrics); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if len(metrics) == 0 {
		t.Error("expected at least one metric")
	}
}

func TestConcurrency(t *testing.T) {
	e := NewMetricsExporter()

	done := make(chan bool)

	// Concurrent writers
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				e.RecordVMLatency(time.Second)
				e.RecordVMError()
				e.RecordStorageMetrics(100, 200)
				e.RecordMigration(true, time.Second)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	if e.VMMigrationCount != 1000 {
		t.Errorf("expected MigrationCount=1000, got %d", e.VMMigrationCount)
	}
}