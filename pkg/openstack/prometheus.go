package openstack

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// MetricsExporter exposes Prometheus metrics for OpenStack resources
type MetricsExporter struct {
	mu sync.RWMutex

	// VM metrics
	VMLatency           time.Duration
	VMMigrationCount    int64
	VMErrorCount        int64
	LastVMUpdate        time.Time

	// Storage metrics
	StorageLatency      time.Duration
	StorageReadBytes    int64
	StorageWriteBytes   int64
	LastStorageUpdate   time.Time

	// Migration metrics
	MigrationsCompleted int64
	MigrationsFailed    int64
	AvgMigrationTime    time.Duration
}

// NewMetricsExporter creates a new MetricsExporter
func NewMetricsExporter() *MetricsExporter {
	return &MetricsExporter{}
}

// RecordVMLatency records the latency of a VM operation
func (e *MetricsExporter) RecordVMLatency(latency time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.VMLatency = latency
	e.VMMigrationCount++
	e.LastVMUpdate = time.Now()
}

// RecordVMError records a VM operation error
func (e *MetricsExporter) RecordVMError() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.VMErrorCount++
}

// RecordStorageMetrics records storage read/write metrics
func (e *MetricsExporter) RecordStorageMetrics(readBytes, writeBytes int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.StorageReadBytes += readBytes
	e.StorageWriteBytes += writeBytes
	e.LastStorageUpdate = time.Now()
}

// RecordMigration records a VM migration result
func (e *MetricsExporter) RecordMigration(success bool, duration time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if success {
		e.MigrationsCompleted++
		e.AvgMigrationTime = duration
	} else {
		e.MigrationsFailed++
	}
}

// PrometheusResponseFormat represents the metrics output for Prometheus
type PrometheusResponseFormat struct {
	Timestamp string `json:"timestamp"`
	Metric    string `json:"metric"`
	Value     string `json:"value"`
	Labels    string `json:"labels,omitempty"`
}

// ExportToJSON exports metrics in a Prometheus-friendly JSON format
func (e *MetricsExporter) ExportToJSON() ([]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var metrics []PrometheusResponseFormat
	now := time.Now().UTC().Format(time.RFC3339)

	// VM metrics
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "vm_migration_latency_seconds",
		Value:     fmt.Sprintf("%.6f", e.VMLatency.Seconds()),
	})
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "vm_migration_count_total",
		Value:     fmt.Sprintf("%d", e.VMMigrationCount),
	})
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "vm_error_count_total",
		Value:     fmt.Sprintf("%d", e.VMErrorCount),
	})

	// Storage metrics
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "storage_read_bytes_total",
		Value:     fmt.Sprintf("%d", e.StorageReadBytes),
	})
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "storage_write_bytes_total",
		Value:     fmt.Sprintf("%d", e.StorageWriteBytes),
	})

	// Migration metrics
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "migrations_completed_total",
		Value:     fmt.Sprintf("%d", e.MigrationsCompleted),
	})
	metrics = append(metrics, PrometheusResponseFormat{
		Timestamp: now,
		Metric:    "migrations_failed_total",
		Value:     fmt.Sprintf("%d", e.MigrationsFailed),
	})
	if e.MigrationsCompleted > 0 {
		metrics = append(metrics, PrometheusResponseFormat{
			Timestamp: now,
			Metric:    "avg_migration_time_seconds",
			Value:     fmt.Sprintf("%.6f", e.AvgMigrationTime.Seconds()),
		})
	}

	return json.MarshalIndent(metrics, "", "  ")
}