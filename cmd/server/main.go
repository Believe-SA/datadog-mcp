// cmd/server/main.go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	v1 "github.com/chussenot/datadog-mcp/internal/api/v1"
)

// MCP Tool definition
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// MCP Content
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// MCP Call Tool Result
type CallToolResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// DataDogMCPHandler handles MCP requests for DataDog API
type DataDogMCPHandler struct {
	client *v1.Client
}

// NewDataDogMCPHandler creates a new DataDog MCP handler
func NewDataDogMCPHandler(apiKey, site string) (*DataDogMCPHandler, error) {
	// Create HTTP client with API key authentication
	client, err := v1.NewClient(site, v1.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("DD-API-KEY", apiKey)
		return nil
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to create DataDog client: %w", err)
	}

	return &DataDogMCPHandler{client: client}, nil
}

// GetTools returns the list of available MCP tools
func (h *DataDogMCPHandler) GetTools() []Tool {
	return []Tool{
		{
			Name:        "list_dashboards",
			Description: "List all dashboards in DataDog",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"filter": map[string]interface{}{
						"type":        "string",
						"description": "Filter dashboards by name or tag",
					},
				},
			},
		},
		{
			Name:        "get_dashboard",
			Description: "Get details of a specific dashboard",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"dashboard_id": map[string]interface{}{
						"type":        "string",
						"description": "The ID of the dashboard to retrieve",
					},
				},
				"required": []string{"dashboard_id"},
			},
		},
		{
			Name:        "list_events",
			Description: "List events from DataDog",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"start": map[string]interface{}{
						"type":        "integer",
						"description": "Start time for events (Unix timestamp)",
					},
					"end": map[string]interface{}{
						"type":        "integer",
						"description": "End time for events (Unix timestamp)",
					},
					"priority": map[string]interface{}{
						"type":        "string",
						"description": "Filter by priority (normal, low)",
					},
					"tags": map[string]interface{}{
						"type":        "string",
						"description": "Filter by tags",
					},
				},
			},
		},
		{
			Name:        "create_event",
			Description: "Create a new event in DataDog",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"title": map[string]interface{}{
						"type":        "string",
						"description": "Event title",
					},
					"text": map[string]interface{}{
						"type":        "string",
						"description": "Event description",
					},
					"priority": map[string]interface{}{
						"type":        "string",
						"description": "Event priority (normal, low)",
						"default":     "normal",
					},
					"tags": map[string]interface{}{
						"type":        "array",
						"items":       map[string]interface{}{"type": "string"},
						"description": "Event tags",
					},
				},
				"required": []string{"title", "text"},
			},
		},
		{
			Name:        "list_api_keys",
			Description: "List all API keys",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "list_application_keys",
			Description: "List all application keys",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "list_downtimes",
			Description: "List all downtimes",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"current_only": map[string]interface{}{
						"type":        "boolean",
						"description": "Show only currently active downtimes",
						"default":     false,
					},
				},
			},
		},
		{
			Name:        "create_downtime",
			Description: "Create a new downtime",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"scope": map[string]interface{}{
						"type":        "array",
						"items":       map[string]interface{}{"type": "string"},
						"description": "Scope of the downtime (e.g., ['host:web1'])",
					},
					"start": map[string]interface{}{
						"type":        "integer",
						"description": "Start time (Unix timestamp)",
					},
					"end": map[string]interface{}{
						"type":        "integer",
						"description": "End time (Unix timestamp)",
					},
					"message": map[string]interface{}{
						"type":        "string",
						"description": "Downtime message",
					},
				},
				"required": []string{"scope", "start", "end", "message"},
			},
		},
		{
			Name:        "submit_metrics",
			Description: "Submit metrics to DataDog",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"series": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"metric": map[string]interface{}{
									"type":        "string",
									"description": "Metric name",
								},
								"points": map[string]interface{}{
									"type":        "array",
									"items":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "number"}},
									"description": "Metric data points [[timestamp, value], ...]",
								},
								"tags": map[string]interface{}{
									"type":        "array",
									"items":       map[string]interface{}{"type": "string"},
									"description": "Metric tags",
								},
							},
							"required": []string{"metric", "points"},
						},
						"description": "Array of metric series",
					},
				},
				"required": []string{"series"},
			},
		},
	}
}

// CallTool executes a tool call
func (h *DataDogMCPHandler) CallTool(ctx context.Context, name string, arguments map[string]interface{}) (*CallToolResult, error) {
	switch name {
	case "list_dashboards":
		return h.listDashboards(ctx, arguments)
	case "get_dashboard":
		return h.getDashboard(ctx, arguments)
	case "list_events":
		return h.listEvents(ctx, arguments)
	case "create_event":
		return h.createEvent(ctx, arguments)
	case "list_api_keys":
		return h.listAPIKeys(ctx, arguments)
	case "list_application_keys":
		return h.listApplicationKeys(ctx, arguments)
	case "list_downtimes":
		return h.listDowntimes(ctx, arguments)
	case "create_downtime":
		return h.createDowntime(ctx, arguments)
	case "submit_metrics":
		return h.submitMetrics(ctx, arguments)
	default:
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Unknown tool: %s", name),
				},
			},
			IsError: true,
		}, nil
	}
}

func (h *DataDogMCPHandler) listDashboards(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	params := &v1.ListDashboardsParams{}

	// Note: The v1 API doesn't have a simple filter parameter
	// We'll use the basic listing without filtering for now

	resp, err := h.client.ListDashboards(ctx, params)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error listing dashboards: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) getDashboard(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	dashboardID, ok := args["dashboard_id"].(string)
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "dashboard_id is required",
				},
			},
			IsError: true,
		}, nil
	}

	resp, err := h.client.GetDashboard(ctx, dashboardID)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error getting dashboard: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) listEvents(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	// Default to last hour if no time range specified
	now := int64(1609459200) // Default timestamp
	startTime := now - 3600  // 1 hour ago
	endTime := now

	if start, ok := args["start"].(float64); ok {
		startTime = int64(start)
	}
	if end, ok := args["end"].(float64); ok {
		endTime = int64(end)
	}

	params := &v1.ListEventsParams{
		Start: startTime,
		End:   endTime,
	}

	if priority, ok := args["priority"].(string); ok {
		priorityEnum := v1.EventPriority(priority)
		params.Priority = &priorityEnum
	}
	if tags, ok := args["tags"].(string); ok {
		params.Tags = &tags
	}

	resp, err := h.client.ListEvents(ctx, params)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error listing events: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) createEvent(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	title, ok := args["title"].(string)
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "title is required",
				},
			},
			IsError: true,
		}, nil
	}

	text, ok := args["text"].(string)
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "text is required",
				},
			},
			IsError: true,
		}, nil
	}

	priority := v1.EventPriority("normal")
	if p, ok := args["priority"].(string); ok {
		priority = v1.EventPriority(p)
	}

	var tags []string
	if t, ok := args["tags"].([]interface{}); ok {
		for _, tag := range t {
			if tagStr, ok := tag.(string); ok {
				tags = append(tags, tagStr)
			}
		}
	}

	eventData := v1.CreateEventJSONRequestBody{
		Title:    title,
		Text:     text,
		Priority: &priority,
		Tags:     &tags,
	}

	resp, err := h.client.CreateEvent(ctx, eventData)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error creating event: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) listAPIKeys(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	resp, err := h.client.ListAPIKeys(ctx)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error listing API keys: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) listApplicationKeys(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	resp, err := h.client.ListApplicationKeys(ctx)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error listing application keys: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) listDowntimes(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	params := &v1.ListDowntimesParams{}

	if currentOnly, ok := args["current_only"].(bool); ok {
		params.CurrentOnly = &currentOnly
	}

	resp, err := h.client.ListDowntimes(ctx, params)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error listing downtimes: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) createDowntime(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	scope, ok := args["scope"].([]interface{})
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "scope is required",
				},
			},
			IsError: true,
		}, nil
	}

	start, ok := args["start"].(float64)
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "start is required",
				},
			},
			IsError: true,
		}, nil
	}

	end, ok := args["end"].(float64)
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "end is required",
				},
			},
			IsError: true,
		}, nil
	}

	message, ok := args["message"].(string)
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "message is required",
				},
			},
			IsError: true,
		}, nil
	}

	var scopeStrings []string
	for _, s := range scope {
		if str, ok := s.(string); ok {
			scopeStrings = append(scopeStrings, str)
		}
	}

	startTime := int64(start)
	endTime := int64(end)

	downtimeData := v1.Downtime{
		Scope:   &scopeStrings,
		Start:   &startTime,
		End:     &endTime,
		Message: &message,
	}

	resp, err := h.client.CreateDowntime(ctx, downtimeData)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error creating downtime: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

func (h *DataDogMCPHandler) submitMetrics(ctx context.Context, args map[string]interface{}) (*CallToolResult, error) {
	series, ok := args["series"].([]interface{})
	if !ok {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: "series is required",
				},
			},
			IsError: true,
		}, nil
	}

	var metricSeries []v1.Series
	for _, s := range series {
		seriesMap, ok := s.(map[string]interface{})
		if !ok {
			continue
		}

		metric, ok := seriesMap["metric"].(string)
		if !ok {
			continue
		}

		points, ok := seriesMap["points"].([]interface{})
		if !ok {
			continue
		}

		var pointPairs []v1.Point
		for _, point := range points {
			if pointArray, ok := point.([]interface{}); ok && len(pointArray) == 2 {
				if timestamp, ok := pointArray[0].(float64); ok {
					if value, ok := pointArray[1].(float64); ok {
						pointPairs = append(pointPairs, v1.Point{timestamp, value})
					}
				}
			}
		}

		var tags []string
		if t, ok := seriesMap["tags"].([]interface{}); ok {
			for _, tag := range t {
				if tagStr, ok := tag.(string); ok {
					tags = append(tags, tagStr)
				}
			}
		}

		metricSeries = append(metricSeries, v1.Series{
			Metric: metric,
			Points: pointPairs,
			Tags:   &tags,
		})
	}

	metricsData := v1.MetricsPayload{
		Series: metricSeries,
	}

	// Convert to JSON for submission
	jsonData, err := json.Marshal(metricsData)
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error marshaling metrics data: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	params := &v1.SubmitMetricsParams{}
	resp, err := h.client.SubmitMetricsWithBody(ctx, params, "application/json", bytes.NewReader(jsonData))
	if err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error submitting metrics: %v", err),
				},
			},
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &CallToolResult{
			Content: []Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error decoding response: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	responseData, _ := json.MarshalIndent(result, "", "  ")
	return &CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: string(responseData),
			},
		},
	}, nil
}

func main() {
	// Get configuration from environment variables
	apiKey := os.Getenv("DATADOG_API_KEY")
	if apiKey == "" {
		log.Fatal("DATADOG_API_KEY environment variable is required")
	}

	site := os.Getenv("DATADOG_SITE")
	if site == "" {
		site = "datadoghq.com" // Default to US site
	}

	// Create DataDog MCP handler
	handler, err := NewDataDogMCPHandler(apiKey, site)
	if err != nil {
		log.Fatalf("Failed to create DataDog MCP handler: %v", err)
	}

	// Create HTTP server for MCP
	http.HandleFunc("/tools", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		tools := handler.GetTools()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tools)
	})

	http.HandleFunc("/call", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		result, err := handler.CallTool(r.Context(), request.Name, request.Arguments)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	// Start the server
	log.Printf("Starting DataDog MCP server on site: %s", site)
	log.Printf("Available endpoints:")
	log.Printf("  GET  /tools - List available tools")
	log.Printf("  POST /call  - Call a tool")
	log.Printf("Server listening on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
