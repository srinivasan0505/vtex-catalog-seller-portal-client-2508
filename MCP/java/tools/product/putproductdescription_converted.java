/**
 * MCP Server function for Update Product Description by Product ID
 */

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.util.*;
import java.util.function.Function;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.JsonNode;

class Put_Api_Catalog_Seller_Portal_Products_Product_Id_DescriptionMCPTool {
    
    public static Function<MCPServer.MCPRequest, MCPServer.MCPToolResult> getPut_Api_Catalog_Seller_Portal_Products_Product_Id_DescriptionHandler(MCPServer.APIConfig config) {
        return (request) -> {
            try {
                Map<String, Object> args = request.getArguments();
                if (args == null) {
                    return new MCPServer.MCPToolResult("Invalid arguments object", true);
                }
                
                List<String> queryParams = new ArrayList<>();
        if (args.containsKey("Content-Type")) {
            queryParams.add("Content-Type=" + args.get("Content-Type"));
        }
        if (args.containsKey("Accept")) {
            queryParams.add("Accept=" + args.get("Accept"));
        }
        if (args.containsKey("productId")) {
            queryParams.add("productId=" + args.get("productId"));
        }
        if (args.containsKey("description")) {
            queryParams.add("description=" + args.get("description"));
        }
                
                String queryString = queryParams.isEmpty() ? "" : "?" + String.join("&", queryParams);
                String url = config.getBaseUrl() + "/api/v2/put_api_catalog_seller_portal_products_product_id_description" + queryString;
                
                HttpClient client = HttpClient.newHttpClient();
                HttpRequest httpRequest = HttpRequest.newBuilder()
                    .uri(URI.create(url))
                    .header("Authorization", "Bearer " + config.getApiKey())
                    .header("Accept", "application/json")
                    .GET()
                    .build();
                
                HttpResponse<String> response = client.send(httpRequest, HttpResponse.BodyHandlers.ofString());
                
                if (response.statusCode() >= 400) {
                    return new MCPServer.MCPToolResult("API error: " + response.body(), true);
                }
                
                // Pretty print JSON
                ObjectMapper mapper = new ObjectMapper();
                JsonNode jsonNode = mapper.readTree(response.body());
                String prettyJson = mapper.writerWithDefaultPrettyPrinter().writeValueAsString(jsonNode);
                
                return new MCPServer.MCPToolResult(prettyJson);
                
            } catch (IOException | InterruptedException e) {
                return new MCPServer.MCPToolResult("Request failed: " + e.getMessage(), true);
            } catch (Exception e) {
                return new MCPServer.MCPToolResult("Unexpected error: " + e.getMessage(), true);
            }
        };
    }
    
    public static MCPServer.Tool createPut_Api_Catalog_Seller_Portal_Products_Product_Id_DescriptionTool(MCPServer.APIConfig config) {
        Map<String, Object> parameters = new HashMap<>();
        parameters.put("type", "object");
        Map<String, Object> properties = new HashMap<>();
        Map<String, Object> Content-TypeProperty = new HashMap<>();
        Content-TypeProperty.put("type", "string");
        Content-TypeProperty.put("required", true);
        Content-TypeProperty.put("description", "Type of the content being sent.");
        properties.put("Content-Type", Content-TypeProperty);
        Map<String, Object> AcceptProperty = new HashMap<>();
        AcceptProperty.put("type", "string");
        AcceptProperty.put("required", true);
        AcceptProperty.put("description", "HTTP Client Negotiation _Accept_ Header. Indicates the types of responses the client can understand.");
        properties.put("Accept", AcceptProperty);
        Map<String, Object> productIdProperty = new HashMap<>();
        productIdProperty.put("type", "string");
        productIdProperty.put("required", true);
        productIdProperty.put("description", "Product unique identifier number.");
        properties.put("productId", productIdProperty);
        Map<String, Object> descriptionProperty = new HashMap<>();
        descriptionProperty.put("type", "string");
        descriptionProperty.put("required", true);
        descriptionProperty.put("description", "Input parameter: Product description.");
        properties.put("description", descriptionProperty);
        parameters.put("properties", properties);
        
        MCPServer.ToolDefinition definition = new MCPServer.ToolDefinition(
            "put_api_catalog_seller_portal_products_product_id_description",
            "Update Product Description by Product ID",
            parameters
        );
        
        return new MCPServer.Tool(definition, getPut_Api_Catalog_Seller_Portal_Products_Product_Id_DescriptionHandler(config));
    }
    
}