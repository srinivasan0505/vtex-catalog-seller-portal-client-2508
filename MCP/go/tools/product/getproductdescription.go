package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/catalog-api-seller-portal/mcp-server/config"
	"github.com/catalog-api-seller-portal/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func GetproductdescriptionHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		productIdVal, ok := args["productId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: productId"), nil
		}
		productId, ok := productIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: productId"), nil
		}
		url := fmt.Sprintf("%s/api/catalog-seller-portal/products/%s/description", cfg.BaseURL, productId)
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
		var result models.GetProductDescription200response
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

func CreateGetproductdescriptionTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_api_catalog-seller-portal_products_productId_description",
		mcp.WithDescription("Get Product Description by Product ID"),
		mcp.WithString("Content-Type", mcp.Required(), mcp.Description("Type of the content being sent.")),
		mcp.WithString("Accept", mcp.Required(), mcp.Description("HTTP Client Negotiation _Accept_ Header. Indicates the types of responses the client can understand.")),
		mcp.WithString("productId", mcp.Required(), mcp.Description("Product unique identifier number.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetproductdescriptionHandler(cfg),
	}
}
