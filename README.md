# DataDog MCP Server

A Model Context Protocol (MCP) server that provides AI assistants with direct access to DataDog's observability platform through a standardized interface.

## 🎯 Purpose

This server bridges the gap between Large Language Models (LLMs) and DataDog's comprehensive observability platform, enabling AI assistants to:

- **Monitor Infrastructure**: Query dashboards, metrics, and host status
- **Manage Events**: Create and retrieve events for incident tracking
- **Analyze Data**: Access logs, traces, and performance metrics
- **Automate Operations**: Interact with monitors, downtimes, and alerts

## 🔧 What is MCP?

The **Model Context Protocol (MCP)** is a standardized way for AI assistants to interact with external tools and data sources. Instead of each AI system building custom integrations, MCP provides a common interface that allows LLMs to:

- Execute tools with structured inputs and outputs
- Access real-time data from external systems
- Maintain context across multiple tool calls
- Provide consistent, reliable integrations

## 📊 DataDog Platform

DataDog is a leading observability platform that provides:

- **Infrastructure Monitoring**: Track server performance, resource usage, and health
- **Application Performance Monitoring (APM)**: Monitor application performance and user experience
- **Log Management**: Centralized logging with powerful search and analysis
- **Real User Monitoring (RUM)**: Track user interactions and frontend performance
- **Security Monitoring**: Detect threats and vulnerabilities across your infrastructure

## 🚀 Quick Start

1. **Build the server**:

   ```bash
   make build
   ```

2. **Configure DataDog API**:

   ```bash
   export DD_API_KEY="your-datadog-api-key"
   export DATADOG_APP_KEY="your-datadog-app-key"  # Optional
   export DATADOG_SITE="datadoghq.eu"  # or datadoghq.com
   ```

3. **Generate MCP configuration**:

   ```bash
   make create-mcp-config
   ```

4. **Run the server**:

   ```bash
   ./build/datadog-mcp-server
   ```

## 📚 Documentation

- **[Available Tools](docs/tools.md)** - Complete list of implementable DataDog tools
- **[Test Documentation](docs/tests.md)** - Test coverage and implementation details

## 🛠️ Available Tools

Currently implemented tools include:

- **Dashboard Management**: List and retrieve dashboards
- **Event Management**: Create and list events
- **Connection Testing**: Verify API connectivity
- **Monitor Management**: (Coming soon)
- **Metrics & Logs**: (Coming soon)

See [docs/tools.md](docs/tools.md) for the complete list and implementation status.

## 🔧 Development

```bash
# Install development tools
make install-dev-tools

# Run tests
make test

# Generate API client
make generate

# Build and test
make build
```
