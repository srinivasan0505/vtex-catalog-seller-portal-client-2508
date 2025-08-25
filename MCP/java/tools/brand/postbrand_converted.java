/**
 * MCP Server function for Create Brand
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

class Post_Api_Catalog_Seller_Portal_BrandsMCPTool {
    
    public static Function<MCPServer.MCPRequest, MCPServer.MCPToolResult> getPost_Api_Catalog_Seller_Portal_BrandsHandler(MCPServer.APIConfig config) {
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
        if (args.containsKey("name")) {
            queryParams.add("name=" + args.get("name"));
        }
        if (args.containsKey("isActive")) {
            queryParams.add("isActive=" + args.get("isActive"));
        }
                
                String queryString = queryParams.isEmpty() ? "" : "?" + String.join("&", queryParams);
                String url = config.getBaseUrl() + "/api/v2/post_api_catalog_seller_portal_brands" + queryString;
                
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
    
    public static MCPServer.Tool createPost_Api_Catalog_Seller_Portal_BrandsTool(MCPServer.APIConfig config) {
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
        Map<String, Object> nameProperty = new HashMap<>();
        nameProperty.put("type", "string");
        nameProperty.put("required", true);
        nameProperty.put("description", "Input parameter: Brand Name.");
        properties.put("name", nameProperty);
        Map<String, Object> isActiveProperty = new HashMap<>();
        isActiveProperty.put("type", "string");
        isActiveProperty.put("required", true);
        isActiveProperty.put("description", "Input parameter: The condition defines if the brand is active (`true`) or inactive (`false`).");
        properties.put("isActive", isActiveProperty);
        parameters.put("properties", properties);
        
        MCPServer.ToolDefinition definition = new MCPServer.ToolDefinition(
            "post_api_catalog_seller_portal_brands",
            "Create Brand",
            parameters
        );
        
        return new MCPServer.Tool(definition, getPost_Api_Catalog_Seller_Portal_BrandsHandler(config));
    }
    
}