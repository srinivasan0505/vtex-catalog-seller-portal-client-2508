/**
 * MCP Server function for Update Product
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

class Put_Api_Catalog_Seller_Portal_Products_Product_IdMCPTool {
    
    public static Function<MCPServer.MCPRequest, MCPServer.MCPToolResult> getPut_Api_Catalog_Seller_Portal_Products_Product_IdHandler(MCPServer.APIConfig config) {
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
        if (args.containsKey("origin")) {
            queryParams.add("origin=" + args.get("origin"));
        }
        if (args.containsKey("slug")) {
            queryParams.add("slug=" + args.get("slug"));
        }
        if (args.containsKey("status")) {
            queryParams.add("status=" + args.get("status"));
        }
        if (args.containsKey("brandId")) {
            queryParams.add("brandId=" + args.get("brandId"));
        }
        if (args.containsKey("taxCode")) {
            queryParams.add("taxCode=" + args.get("taxCode"));
        }
        if (args.containsKey("externalId")) {
            queryParams.add("externalId=" + args.get("externalId"));
        }
        if (args.containsKey("id")) {
            queryParams.add("id=" + args.get("id"));
        }
        if (args.containsKey("transportModal")) {
            queryParams.add("transportModal=" + args.get("transportModal"));
        }
        if (args.containsKey("name")) {
            queryParams.add("name=" + args.get("name"));
        }
        if (args.containsKey("images")) {
            queryParams.add("images=" + args.get("images"));
        }
        if (args.containsKey("specs")) {
            queryParams.add("specs=" + args.get("specs"));
        }
        if (args.containsKey("skus")) {
            queryParams.add("skus=" + args.get("skus"));
        }
        if (args.containsKey("attributes")) {
            queryParams.add("attributes=" + args.get("attributes"));
        }
        if (args.containsKey("categoryIds")) {
            queryParams.add("categoryIds=" + args.get("categoryIds"));
        }
                
                String queryString = queryParams.isEmpty() ? "" : "?" + String.join("&", queryParams);
                String url = config.getBaseUrl() + "/api/v2/put_api_catalog_seller_portal_products_product_id" + queryString;
                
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
    
    public static MCPServer.Tool createPut_Api_Catalog_Seller_Portal_Products_Product_IdTool(MCPServer.APIConfig config) {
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
        Map<String, Object> originProperty = new HashMap<>();
        originProperty.put("type", "string");
        originProperty.put("required", true);
        originProperty.put("description", "Input parameter: Origin account of the product. It is not possible to alter products where the origin is `marketplace`.");
        properties.put("origin", originProperty);
        Map<String, Object> slugProperty = new HashMap<>();
        slugProperty.put("type", "string");
        slugProperty.put("required", true);
        slugProperty.put("description", "Input parameter: Reference of the product in the URL of the store.");
        properties.put("slug", slugProperty);
        Map<String, Object> statusProperty = new HashMap<>();
        statusProperty.put("type", "string");
        statusProperty.put("required", true);
        statusProperty.put("description", "Input parameter: Status of the product. Its values can be `active` or `inactive`.");
        properties.put("status", statusProperty);
        Map<String, Object> brandIdProperty = new HashMap<>();
        brandIdProperty.put("type", "string");
        brandIdProperty.put("required", true);
        brandIdProperty.put("description", "Input parameter: Product's Brand unique identifier number.");
        properties.put("brandId", brandIdProperty);
        Map<String, Object> taxCodeProperty = new HashMap<>();
        taxCodeProperty.put("type", "string");
        taxCodeProperty.put("required", false);
        taxCodeProperty.put("description", "Input parameter: Product tax code.");
        properties.put("taxCode", taxCodeProperty);
        Map<String, Object> externalIdProperty = new HashMap<>();
        externalIdProperty.put("type", "string");
        externalIdProperty.put("required", false);
        externalIdProperty.put("description", "Input parameter: Product reference unique identifier number in the store.");
        properties.put("externalId", externalIdProperty);
        Map<String, Object> idProperty = new HashMap<>();
        idProperty.put("type", "string");
        idProperty.put("required", false);
        idProperty.put("description", "Input parameter: Product's unique identifier number.");
        properties.put("id", idProperty);
        Map<String, Object> transportModalProperty = new HashMap<>();
        transportModalProperty.put("type", "string");
        transportModalProperty.put("required", false);
        transportModalProperty.put("description", "Input parameter: Transport modal of the product.");
        properties.put("transportModal", transportModalProperty);
        Map<String, Object> nameProperty = new HashMap<>();
        nameProperty.put("type", "string");
        nameProperty.put("required", true);
        nameProperty.put("description", "Input parameter: Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.");
        properties.put("name", nameProperty);
        Map<String, Object> imagesProperty = new HashMap<>();
        imagesProperty.put("type", "string");
        imagesProperty.put("required", true);
        imagesProperty.put("description", "Input parameter: Information of the images of the product.");
        properties.put("images", imagesProperty);
        Map<String, Object> specsProperty = new HashMap<>();
        specsProperty.put("type", "string");
        specsProperty.put("required", true);
        specsProperty.put("description", "Input parameter: Specifications that will differentiate the possible product SKUs.");
        properties.put("specs", specsProperty);
        Map<String, Object> skusProperty = new HashMap<>();
        skusProperty.put("type", "string");
        skusProperty.put("required", true);
        skusProperty.put("description", "Input parameter: SKUs of the product.");
        properties.put("skus", skusProperty);
        Map<String, Object> attributesProperty = new HashMap<>();
        attributesProperty.put("type", "string");
        attributesProperty.put("required", true);
        attributesProperty.put("description", "Input parameter: Attributes of the product. Attributes are additional properties used to create site browsing filters.");
        properties.put("attributes", attributesProperty);
        Map<String, Object> categoryIdsProperty = new HashMap<>();
        categoryIdsProperty.put("type", "string");
        categoryIdsProperty.put("required", true);
        categoryIdsProperty.put("description", "Input parameter: Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.");
        properties.put("categoryIds", categoryIdsProperty);
        parameters.put("properties", properties);
        
        MCPServer.ToolDefinition definition = new MCPServer.ToolDefinition(
            "put_api_catalog_seller_portal_products_product_id",
            "Update Product",
            parameters
        );
        
        return new MCPServer.Tool(definition, getPut_Api_Catalog_Seller_Portal_Products_Product_IdHandler(config));
    }
    
}