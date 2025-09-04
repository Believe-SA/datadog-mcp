// internal/types/types_test.go
package types

import (
	"testing"

	"github.com/chussenot/datadog-mcp/internal/testutil"
)

func TestListDashboardsArgs(t *testing.T) {
	// Test with filter
	args := ListDashboardsArgs{
		Filter: testutil.StringPtr("test-dashboard"),
	}

	if args.Filter == nil {
		t.Error("Expected Filter to be set")
	}
	if *args.Filter != "test-dashboard" {
		t.Errorf("Expected Filter to be 'test-dashboard', got '%s'", *args.Filter)
	}

	// Test without filter
	argsNoFilter := ListDashboardsArgs{}
	if argsNoFilter.Filter != nil {
		t.Error("Expected Filter to be nil when not set")
	}
}

func TestGetDashboardArgs(t *testing.T) {
	args := GetDashboardArgs{
		DashboardID: "abc-123-def",
	}

	if args.DashboardID != "abc-123-def" {
		t.Errorf("Expected DashboardID to be 'abc-123-def', got '%s'", args.DashboardID)
	}
}

func TestListEventsArgs(t *testing.T) {
	start := int64(1609459200) // 2021-01-01 00:00:00 UTC
	end := int64(1609545600)   // 2021-01-02 00:00:00 UTC

	args := ListEventsArgs{
		Start:    &start,
		End:      &end,
		Priority: testutil.StringPtr("normal"),
		Tags:     testutil.StringPtr("env:production"),
	}

	if args.Start == nil || *args.Start != start {
		t.Error("Start time not set correctly")
	}
	if args.End == nil || *args.End != end {
		t.Error("End time not set correctly")
	}
	if args.Priority == nil || *args.Priority != "normal" {
		t.Error("Priority not set correctly")
	}
	if args.Tags == nil || *args.Tags != "env:production" {
		t.Error("Tags not set correctly")
	}
}

func TestCreateEventArgs(t *testing.T) {
	args := CreateEventArgs{
		Title:    "Test Event",
		Text:     "This is a test event description",
		Priority: testutil.StringPtr("low"),
		Tags:     []string{"env:test", "service:api"},
	}

	if args.Title != "Test Event" {
		t.Errorf("Expected Title to be 'Test Event', got '%s'", args.Title)
	}
	if args.Text != "This is a test event description" {
		t.Errorf("Expected Text to be 'This is a test event description', got '%s'", args.Text)
	}
	if args.Priority == nil || *args.Priority != "low" {
		t.Error("Priority not set correctly")
	}
	if len(args.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(args.Tags))
	}
}

