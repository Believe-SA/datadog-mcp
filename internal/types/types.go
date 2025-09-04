// internal/types/types.go
package types

// Common tool argument types used across different tool packages

// ListDashboardsArgs represents arguments for listing dashboards
type ListDashboardsArgs struct {
	Filter *string `json:"filter,omitempty" jsonschema:"filter dashboards by name or tag"`
}

// GetDashboardArgs represents arguments for getting a specific dashboard
type GetDashboardArgs struct {
	DashboardID string `json:"dashboard_id" jsonschema:"the ID of the dashboard to retrieve"`
}

// ListEventsArgs represents arguments for listing events
type ListEventsArgs struct {
	Start    *int64  `json:"start,omitempty" jsonschema:"start time for events (Unix timestamp)"`
	End      *int64  `json:"end,omitempty" jsonschema:"end time for events (Unix timestamp)"`
	Priority *string `json:"priority,omitempty" jsonschema:"filter by priority (normal, low)"`
	Tags     *string `json:"tags,omitempty" jsonschema:"filter by tags"`
}

// CreateEventArgs represents arguments for creating events
type CreateEventArgs struct {
	Title    string   `json:"title" jsonschema:"event title"`
	Text     string   `json:"text" jsonschema:"event description"`
	Priority *string  `json:"priority,omitempty" jsonschema:"event priority (normal, low)"`
	Tags     []string `json:"tags,omitempty" jsonschema:"event tags"`
}

// ListMonitorsArgs represents arguments for listing monitors
type ListMonitorsArgs struct {
	GroupStates *string `json:"group_states,omitempty" jsonschema:"filter by group states"`
	Name        *string `json:"name,omitempty" jsonschema:"filter by monitor name"`
	Tags        *string `json:"tags,omitempty" jsonschema:"filter by tags"`
}

// GetMonitorArgs represents arguments for getting a specific monitor
type GetMonitorArgs struct {
	MonitorID int64 `json:"monitor_id" jsonschema:"the ID of the monitor to retrieve"`
}

// SubmitMetricsArgs represents arguments for submitting metrics
type SubmitMetricsArgs struct {
	Series []MetricSeries `json:"series" jsonschema:"array of metric series to submit"`
}

// MetricSeries represents a single metric series
type MetricSeries struct {
	Metric string      `json:"metric" jsonschema:"metric name"`
	Points [][]float64 `json:"points" jsonschema:"array of [timestamp, value] pairs"`
	Type   *string     `json:"type,omitempty" jsonschema:"metric type (gauge, count, rate)"`
	Host   *string     `json:"host,omitempty" jsonschema:"host name"`
	Tags   []string    `json:"tags,omitempty" jsonschema:"metric tags"`
	Unit   *string     `json:"unit,omitempty" jsonschema:"metric unit"`
}

// QueryMetricsArgs represents arguments for querying metrics
type QueryMetricsArgs struct {
	Query      string  `json:"query" jsonschema:"metric query string"`
	From       int64   `json:"from" jsonschema:"start time (Unix timestamp)"`
	To         int64   `json:"to" jsonschema:"end time (Unix timestamp)"`
	Aggregator *string `json:"aggregator,omitempty" jsonschema:"aggregation method (avg, sum, min, max, count)"`
}
