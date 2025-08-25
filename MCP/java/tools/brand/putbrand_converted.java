/**
 * MCP Server function for Update Brand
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

class Put_Api_Catalog_Seller_Portal_Brands_Brand_IdMCPTool {
    
    public static Function<MCPServer.MCPRequest, MCPServer.MCPToolResult> getPut_Api_Catalog_Seller_Portal_Brands_Brand_IdHandler(MCPServer.APIConfig config) {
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
        if (args.containsKey("brandId")) {
            queryParams.add("brandId=" + args.get("brandId"));
        }
        if (args.containsKey("name")) {
            queryParams.add("name=" + args.get("name"));
        }
        if (args.containsKey("id")) {
            queryParams.add("id=" + args.get("id"));
        }
        if (args.containsKey("isActive")) {
            queryParams.add("isActive=" + args.get("isActive"));
        }
                
                String queryString = queryParams.isEmpty() ? "" : "?" + String.join("&", queryParams);
                String url = config.getBaseUrl() + "/api/v2/put_api_catalog_seller_portal_brands_brand_id" + queryString;
                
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
    
    public static MCPServer.Tool createPut_Api_Catalog_Seller_Portal_Brands_Brand_IdTool(MCPServer.APIConfig config) {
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
        Map<String, Object> brandIdProperty = new HashMap<>();
        brandIdProperty.put("type", "string");
        brandIdProperty.put("required", true);
        brandIdProperty.put("description", "Brand unique identifier number.");
        properties.put("brandId", brandIdProperty);
        Map<String, Object> nameProperty = new HashMap<>();
        nameProperty.put("type", "string");
        nameProperty.put("required", true);
        nameProperty.put("description", "Input parameter: Brand Name.");
        properties.put("name", nameProperty);
        Map<String, Object> idProperty = new HashMap<>();
        idProperty.put("type", "string");
        idProperty.put("required", true);
        idProperty.put("description", "Input parameter: Brand unique identifier number.");
        properties.put("id", idProperty);
        Map<String, Object> isActiveProperty = new HashMap<>();
        isActiveProperty.put("type", "string");
        isActiveProperty.put("required", true);
        isActiveProperty.put("description", "Input parameter: The condition defines if the brand is active (`true`) or inactive (`false`).");
        properties.put("isActive", isActiveProperty);
        parameters.put("properties", properties);
        
        MCPServer.ToolDefinition definition = new MCPServer.ToolDefinition(
            "put_api_catalog_seller_portal_brands_brand_id",
            "Update Brand",
            parameters
        );
        
        return new MCPServer.Tool(definition, getPut_Api_Catalog_Seller_Portal_Brands_Brand_IdHandler(config));
    }
    
}