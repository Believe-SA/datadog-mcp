// cmd/server/main.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	v1 "github.com/chussenot/datadog-mcp/internal/api/v1"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tool arguments exposed to MCP clients
type ListDashboardsArgs struct {
	Filter *string `json:"filter,omitempty" jsonschema:"filter dashboards by name or tag"`
}

type GetDashboardArgs struct {
	DashboardID string `json:"dashboard_id" jsonschema:"the ID of the dashboard to retrieve"`
}

type ListEventsArgs struct {
	Start    *int64  `json:"start,omitempty" jsonschema:"start time for events (Unix timestamp)"`
	End      *int64  `json:"end,omitempty" jsonschema:"end time for events (Unix timestamp)"`
	Priority *string `json:"priority,omitempty" jsonschema:"filter by priority (normal, low)"`
	Tags     *string `json:"tags,omitempty" jsonschema:"filter by tags"`
}

type CreateEventArgs struct {
	Title    string   `json:"title" jsonschema:"event title"`
	Text     string   `json:"text" jsonschema:"event description"`
	Priority *string  `json:"priority,omitempty" jsonschema:"event priority (normal, low)"`
	Tags     []string `json:"tags,omitempty" jsonschema:"event tags"`
}

func main() {
	ctx := context.Background()

	log.Println("🚀 Starting DataDog MCP server...")

	// Get configuration from environment
	apiKey := os.Getenv("DD_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ DD_API_KEY environment variable is required")
	}

	site := os.Getenv("DATADOG_SITE")
	if site == "" {
		site = "datadoghq.eu"
		log.Printf("📝 Using default site: %s", site)
	}

	// Create DataDog client with authentication
	client, err := createDataDogClient(apiKey, site)
	if err != nil {
		log.Fatalf("❌ Failed to create DataDog client: %v", err)
	}

	// Create server with options
	opts := &mcp.ServerOptions{
		Instructions: "DataDog MCP server for monitoring, dashboards, and metrics",
		InitializedHandler: func(ctx context.Context, req *mcp.InitializedRequest) {
			log.Println("✅ Client session initialized - DataDog tools are now available")
		},
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "datadog-mcp",
		Version: "1.0.0",
	}, opts)

	log.Println("📝 Registering DataDog tools...")

	// Register tools using the proper MCP pattern
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_dashboards",
		Description: "List all dashboards in DataDog",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListDashboardsArgs) (*mcp.CallToolResult, any, error) {
		return callListDashboards(ctx, client, args)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_dashboard",
		Description: "Get details of a specific dashboard",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetDashboardArgs) (*mcp.CallToolResult, any, error) {
		return callGetDashboard(ctx, client, args)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_events",
		Description: "List events from DataDog",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListEventsArgs) (*mcp.CallToolResult, any, error) {
		return callListEvents(ctx, client, args)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_event",
		Description: "Create a new event in DataDog",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateEventArgs) (*mcp.CallToolResult, any, error) {
		return callCreateEvent(ctx, client, args)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "test_connection",
		Description: "Test DataDog API connectivity and authentication",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		return callTestConnection(ctx, client)
	})

	log.Println("✅ DataDog tools registered successfully")
	log.Printf("🔄 Starting server over stdio for site: %s", site)

	// Add logging transport for debugging
	transport := &mcp.LoggingTransport{
		Transport: &mcp.StdioTransport{},
		Writer:    os.Stderr,
	}

	// Run over stdio (great for local MCP clients)
	if err := server.Run(ctx, transport); err != nil {
		log.Printf("❌ Server failed: %v", err)
		log.Fatal(err)
	}
}

// Helper function to create DataDog client with authentication
func createDataDogClient(apiKey, site string) (*v1.ClientWithResponses, error) {
	log.Printf("🔧 Creating DataDog client for site: %s", site)
	log.Printf("🔧 API Key length: %d characters", len(apiKey))
	log.Printf("🔧 API Key prefix: %s...", apiKey[:min(8, len(apiKey))])

	// Create HTTP client with timeout
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create request editor to add API key authentication
	editor := v1.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		log.Printf("🌐 Making request to: %s %s", req.Method, req.URL.String())
		req.Header.Set("DD-API-KEY", apiKey)
		log.Printf("🔑 Added DD-API-KEY header: %s...", apiKey[:min(8, len(apiKey))])

		// Also try adding application key if available
		if appKey := os.Getenv("DATADOG_APP_KEY"); appKey != "" {
			req.Header.Set("DD-APPLICATION-KEY", appKey)
			log.Printf("🔑 Added DD-APPLICATION-KEY header: %s...", appKey[:min(8, len(appKey))])
		} else {
			log.Printf("⚠️  No DATADOG_APP_KEY found, using API key only")
		}

		return nil
	})

	// Create client with base URL and authentication
	baseURL := fmt.Sprintf("https://api.%s", site)
	log.Printf("🌐 DataDog API Base URL: %s", baseURL)

	client, err := v1.NewClientWithResponses(baseURL, v1.WithHTTPClient(httpClient), editor)
	if err != nil {
		log.Printf("❌ Failed to create DataDog client: %v", err)
		return nil, fmt.Errorf("failed to create DataDog client: %w", err)
	}

	log.Printf("✅ DataDog client created successfully")
	return client, nil
}

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Tool implementation functions

func callListDashboards(ctx context.Context, client *v1.ClientWithResponses, args ListDashboardsArgs) (*mcp.CallToolResult, any, error) {
	log.Printf("🔍 Calling DataDog API: ListDashboards with filter: %v", args.Filter)

	// Call the real DataDog API
	resp, err := client.ListDashboardsWithResponse(ctx, &v1.ListDashboardsParams{})
	if err != nil {
		log.Printf("❌ API call error: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API call failed: %v", err)}},
		}, nil, nil
	}

	log.Printf("📊 API Response Status: %d", resp.StatusCode())
	log.Printf("📊 API Response Headers: %+v", resp.HTTPResponse.Header)

	// Check response status
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		body := "No response body"
		if resp.Body != nil {
			body = string(resp.Body)
		}
		log.Printf("❌ API error response: status %d, body: %s", resp.StatusCode(), body)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API returned status %d: %s", resp.StatusCode(), body)}},
		}, nil, nil
	}

	// Check if we have JSON response data
	if resp.JSON200 == nil {
		log.Printf("❌ No JSON200 data in response")
		log.Printf("❌ Response body: %s", string(resp.Body))
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: "No JSON response data available"}},
		}, nil, nil
	}

	// Convert the response to JSON string
	jsonBytes, err := json.Marshal(resp.JSON200)
	if err != nil {
		log.Printf("❌ Failed to marshal JSON response: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to marshal response: %v", err)}},
		}, nil, nil
	}

	dashboardCount := 0
	if resp.JSON200 != nil && resp.JSON200.Dashboards != nil {
		dashboardCount = len(*resp.JSON200.Dashboards)
	}
	log.Printf("✅ Successfully retrieved %d dashboards", dashboardCount)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonBytes)},
		},
	}, nil, nil
}

func callGetDashboard(ctx context.Context, client *v1.ClientWithResponses, args GetDashboardArgs) (*mcp.CallToolResult, any, error) {
	log.Printf("🔍 Calling DataDog API: GetDashboard with ID: %s", args.DashboardID)
	log.Printf("🔍 Request context: %+v", ctx)

	// Call the real DataDog API
	resp, err := client.GetDashboardWithResponse(ctx, args.DashboardID)
	if err != nil {
		log.Printf("❌ API call error: %v", err)
		log.Printf("❌ Error type: %T", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API call failed: %v", err)}},
		}, nil, nil
	}

	log.Printf("📊 API Response Status: %d", resp.StatusCode())
	log.Printf("📊 API Response Headers: %+v", resp.HTTPResponse.Header)

	// Check response status
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		body := "No response body"
		if resp.Body != nil {
			body = string(resp.Body)
		}
		log.Printf("❌ API error response: status %d, body: %s", resp.StatusCode(), body)
		log.Printf("❌ Full response headers: %+v", resp.HTTPResponse.Header)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API returned status %d: %s", resp.StatusCode(), body)}},
		}, nil, nil
	}

	// Check if we have JSON response data
	if resp.JSON200 == nil {
		log.Printf("❌ No JSON200 data in response")
		log.Printf("❌ Response body: %s", string(resp.Body))
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: "No JSON response data available"}},
		}, nil, nil
	}

	// Convert the response to JSON string
	jsonBytes, err := json.Marshal(resp.JSON200)
	if err != nil {
		log.Printf("❌ Failed to marshal JSON response: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to marshal response: %v", err)}},
		}, nil, nil
	}

	log.Printf("✅ Successfully retrieved dashboard: %s", resp.JSON200.Title)
	log.Printf("✅ Dashboard ID: %s", *resp.JSON200.Id)
	log.Printf("✅ Response size: %d bytes", len(jsonBytes))
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonBytes)},
		},
	}, nil, nil
}

func callTestConnection(ctx context.Context, client *v1.ClientWithResponses) (*mcp.CallToolResult, any, error) {
	log.Printf("🧪 Testing DataDog API connection...")

	// Try to list dashboards as a simple connectivity test
	resp, err := client.ListDashboardsWithResponse(ctx, &v1.ListDashboardsParams{})
	if err != nil {
		log.Printf("❌ Connection test failed: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Connection test failed: %v", err)}},
		}, nil, nil
	}

	log.Printf("📊 Connection test response status: %d", resp.StatusCode())
	log.Printf("📊 Response headers: %+v", resp.HTTPResponse.Header)

	if resp.StatusCode() == 401 {
		body := "No response body"
		if resp.Body != nil {
			body = string(resp.Body)
		}
		log.Printf("❌ Authentication failed: %s", body)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Authentication failed (401): %s. Please check your DATADOG_API_KEY.", body)}},
		}, nil, nil
	}

	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		body := "No response body"
		if resp.Body != nil {
			body = string(resp.Body)
		}
		log.Printf("❌ API error: status %d, body: %s", resp.StatusCode(), body)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API error (status %d): %s", resp.StatusCode(), body)}},
		}, nil, nil
	}

	log.Printf("✅ Connection test successful!")
	result := map[string]interface{}{
		"status":      "success",
		"message":     "DataDog API connection is working",
		"status_code": resp.StatusCode(),
		"headers":     resp.HTTPResponse.Header,
	}

	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to marshal result: %v", err)}},
		}, nil, nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonBytes)},
		},
	}, nil, nil
}

func callListEvents(ctx context.Context, client *v1.ClientWithResponses, args ListEventsArgs) (*mcp.CallToolResult, any, error) {
	// Default to last hour if no time range specified
	now := time.Now().Unix()
	startTime := now - 3600 // 1 hour ago
	endTime := now

	if args.Start != nil {
		startTime = *args.Start
	}
	if args.End != nil {
		endTime = *args.End
	}

	params := &v1.ListEventsParams{
		Start: startTime,
		End:   endTime,
	}

	if args.Priority != nil {
		priority := v1.EventPriority(*args.Priority)
		params.Priority = &priority
	}
	if args.Tags != nil {
		params.Tags = args.Tags
	}

	log.Printf("🔍 Calling DataDog API: ListEvents with params: %+v", params)
	resp, err := client.ListEventsWithResponse(ctx, params)
	if err != nil {
		log.Printf("❌ API call error: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API call failed: %v", err)}},
		}, nil, nil
	}

	log.Printf("📊 API Response Status: %d", resp.StatusCode())
	log.Printf("📊 API Response Headers: %+v", resp.HTTPResponse.Header)

	// Check response status
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		body := "No response body"
		if resp.Body != nil {
			body = string(resp.Body)
		}
		log.Printf("❌ API error response: status %d, body: %s", resp.StatusCode(), body)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API returned status %d: %s", resp.StatusCode(), body)}},
		}, nil, nil
	}

	// Check if we have JSON response data
	if resp.JSON200 == nil {
		log.Printf("❌ No JSON200 data in response")
		log.Printf("❌ Response body: %s", string(resp.Body))
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: "No JSON response data available"}},
		}, nil, nil
	}

	// Convert the response to JSON string
	jsonBytes, err := json.Marshal(resp.JSON200)
	if err != nil {
		log.Printf("❌ Failed to marshal JSON response: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to marshal response: %v", err)}},
		}, nil, nil
	}

	log.Printf("✅ Successfully retrieved events")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonBytes)},
		},
	}, nil, nil
}

func callCreateEvent(ctx context.Context, client *v1.ClientWithResponses, args CreateEventArgs) (*mcp.CallToolResult, any, error) {
	priority := v1.EventPriorityNORMAL
	if args.Priority != nil {
		priority = v1.EventPriority(*args.Priority)
	}

	event := v1.EventCreateRequest{
		Title:    args.Title,
		Text:     args.Text,
		Priority: &priority,
		Tags:     &args.Tags,
	}

	log.Printf("🔍 Calling DataDog API: CreateEvent with title: %s", args.Title)
	resp, err := client.CreateEventWithResponse(ctx, event)
	if err != nil {
		log.Printf("❌ API call error: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API call failed: %v", err)}},
		}, nil, nil
	}

	log.Printf("📊 API Response Status: %d", resp.StatusCode())
	log.Printf("📊 API Response Headers: %+v", resp.HTTPResponse.Header)

	// Check response status
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		body := "No response body"
		if resp.Body != nil {
			body = string(resp.Body)
		}
		log.Printf("❌ API error response: status %d, body: %s", resp.StatusCode(), body)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("API returned status %d: %s", resp.StatusCode(), body)}},
		}, nil, nil
	}

	// Check if we have JSON response data (CreateEvent returns 202)
	if resp.JSON202 == nil {
		log.Printf("❌ No JSON202 data in response")
		log.Printf("❌ Response body: %s", string(resp.Body))
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: "No JSON response data available"}},
		}, nil, nil
	}

	// Convert the response to JSON string
	jsonBytes, err := json.Marshal(resp.JSON202)
	if err != nil {
		log.Printf("❌ Failed to marshal JSON response: %v", err)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to marshal response: %v", err)}},
		}, nil, nil
	}

	log.Printf("✅ Successfully created event: %s", resp.JSON202.Event.Title)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonBytes)},
		},
	}, nil, nil
}
