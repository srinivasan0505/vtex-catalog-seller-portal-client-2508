/**
 * MCP Server function for Get List of Brands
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

class Get_Api_Catalog_Seller_Portal_BrandsMCPTool {
    
    public static Function<MCPServer.MCPRequest, MCPServer.MCPToolResult> getGet_Api_Catalog_Seller_Portal_BrandsHandler(MCPServer.APIConfig config) {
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
        if (args.containsKey("q")) {
            queryParams.add("q=" + args.get("q"));
        }
        if (args.containsKey("from")) {
            queryParams.add("from=" + args.get("from"));
        }
        if (args.containsKey("to")) {
            queryParams.add("to=" + args.get("to"));
        }
        if (args.containsKey("orderBy")) {
            queryParams.add("orderBy=" + args.get("orderBy"));
        }
        if (args.containsKey("name")) {
            queryParams.add("name=" + args.get("name"));
        }
                
                String queryString = queryParams.isEmpty() ? "" : "?" + String.join("&", queryParams);
                String url = config.getBaseUrl() + "/api/v2/get_api_catalog_seller_portal_brands" + queryString;
                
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
    
    public static MCPServer.Tool createGet_Api_Catalog_Seller_Portal_BrandsTool(MCPServer.APIConfig config) {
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
        Map<String, Object> qProperty = new HashMap<>();
        qProperty.put("type", "string");
        qProperty.put("required", false);
        qProperty.put("description", "Search word.");
        properties.put("q", qProperty);
        Map<String, Object> fromProperty = new HashMap<>();
        fromProperty.put("type", "string");
        fromProperty.put("required", false);
        fromProperty.put("description", "The first page of the interval of the brand list.");
        properties.put("from", fromProperty);
        Map<String, Object> toProperty = new HashMap<>();
        toProperty.put("type", "string");
        toProperty.put("required", false);
        toProperty.put("description", "The last page of the interval of the brand list.");
        properties.put("to", toProperty);
        Map<String, Object> orderByProperty = new HashMap<>();
        orderByProperty.put("type", "string");
        orderByProperty.put("required", false);
        orderByProperty.put("description", "The order that the list is displayed. You can select `name`, or `updated_at` to select the order criteria. Then you can add `,` , `asc` or `desc` to define the brands order.");
        properties.put("orderBy", orderByProperty);
        Map<String, Object> nameProperty = new HashMap<>();
        nameProperty.put("type", "string");
        nameProperty.put("required", false);
        nameProperty.put("description", "Brand name.");
        properties.put("name", nameProperty);
        parameters.put("properties", properties);
        
        MCPServer.ToolDefinition definition = new MCPServer.ToolDefinition(
            "get_api_catalog_seller_portal_brands",
            "Get List of Brands",
            parameters
        );
        
        return new MCPServer.Tool(definition, getGet_Api_Catalog_Seller_Portal_BrandsHandler(config));
    }
    
}