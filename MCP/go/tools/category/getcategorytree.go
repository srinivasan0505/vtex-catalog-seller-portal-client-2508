package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/catalog-api-seller-portal/mcp-server/config"
	"github.com/catalog-api-seller-portal/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func GetcategorytreeHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["depth"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("depth=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/api/catalog-seller-portal/category-tree%s", cfg.BaseURL, queryString)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Fallback to single auth parameter
		if cfg.APIKey != "" {
			req.Header.Set("X-VTEX-API-AppKey", cfg.APIKey)
		}
		req.Header.Set("Accept", "application/json")
		if val, ok := args["Content-Type"]; ok {
			req.Header.Set("Content-Type", fmt.Sprintf("%v", val))
		}
		if val, ok := args["Accept"]; ok {
			req.Header.Set("Accept", fmt.Sprintf("%v", val))
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.GetCategoryTree200response
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateGetcategorytreeTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_api_catalog-seller-portal_category-tree",
		mcp.WithDescription("Get Category Tree"),
		mcp.WithString("Content-Type", mcp.Required(), mcp.Description("Type of the content being sent.")),
		mcp.WithString("Accept", mcp.Required(), mcp.Description("HTTP Client Negotiation _Accept_ Header. Indicates the types of responses the client can understand.")),
		mcp.WithNumber("depth", mcp.Description("Category tree level.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetcategorytreeHandler(cfg),
	}
}
