package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"bytes"

	"github.com/catalog-api-seller-portal/mcp-server/config"
	"github.com/catalog-api-seller-portal/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func PutproductHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		// Create properly typed request body using the generated schema
		var requestBody models.PutProductrequest
		
		// Optimized: Single marshal/unmarshal with JSON tags handling field mapping
		if argsJSON, err := json.Marshal(args); err == nil {
			if err := json.Unmarshal(argsJSON, &requestBody); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to convert arguments to request type: %v", err)), nil
			}
		} else {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
		}
		
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to encode request body", err), nil
		}
		url := fmt.Sprintf("%s/api/catalog-seller-portal/products/%s", cfg.BaseURL, productId)
		req, err := http.NewRequest("PUT", url, bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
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
		var result map[string]interface{}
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

func CreatePutproductTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_api_catalog-seller-portal_products_productId",
		mcp.WithDescription("Update Product"),
		mcp.WithString("Content-Type", mcp.Required(), mcp.Description("Type of the content being sent.")),
		mcp.WithString("Accept", mcp.Required(), mcp.Description("HTTP Client Negotiation _Accept_ Header. Indicates the types of responses the client can understand.")),
		mcp.WithString("productId", mcp.Required(), mcp.Description("Product unique identifier number.")),
		mcp.WithString("origin", mcp.Required(), mcp.Description("Input parameter: Origin account of the product. It is not possible to alter products where the origin is `marketplace`.")),
		mcp.WithString("slug", mcp.Required(), mcp.Description("Input parameter: Reference of the product in the URL of the store.")),
		mcp.WithArray("images", mcp.Required(), mcp.Description("Input parameter: Information of the images of the product.")),
		mcp.WithArray("specs", mcp.Required(), mcp.Description("Input parameter: Specifications that will differentiate the possible product SKUs.")),
		mcp.WithString("status", mcp.Required(), mcp.Description("Input parameter: Status of the product. Its values can be `active` or `inactive`.")),
		mcp.WithString("brandId", mcp.Required(), mcp.Description("Input parameter: Product's Brand unique identifier number.")),
		mcp.WithArray("skus", mcp.Required(), mcp.Description("Input parameter: SKUs of the product.")),
		mcp.WithString("taxCode", mcp.Description("Input parameter: Product tax code.")),
		mcp.WithArray("attributes", mcp.Required(), mcp.Description("Input parameter: Attributes of the product. Attributes are additional properties used to create site browsing filters.")),
		mcp.WithArray("categoryIds", mcp.Required(), mcp.Description("Input parameter: Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.")),
		mcp.WithString("externalId", mcp.Description("Input parameter: Product reference unique identifier number in the store.")),
		mcp.WithString("id", mcp.Description("Input parameter: Product's unique identifier number.")),
		mcp.WithString("transportModal", mcp.Description("Input parameter: Transport modal of the product.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Input parameter: Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    PutproductHandler(cfg),
	}
}
