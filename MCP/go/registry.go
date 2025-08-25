package main

import (
	"github.com/catalog-api-seller-portal/mcp-server/config"
	"github.com/catalog-api-seller-portal/mcp-server/models"
	tools_sku "github.com/catalog-api-seller-portal/mcp-server/tools/sku"
	tools_brand "github.com/catalog-api-seller-portal/mcp-server/tools/brand"
	tools_category "github.com/catalog-api-seller-portal/mcp-server/tools/category"
	tools_product "github.com/catalog-api-seller-portal/mcp-server/tools/product"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_sku.CreateSearchskuTool(cfg),
		tools_brand.CreateGetbrandTool(cfg),
		tools_brand.CreatePutbrandTool(cfg),
		tools_category.CreateCreatecategoryTool(cfg),
		tools_product.CreatePostproductTool(cfg),
		tools_sku.CreateListskuTool(cfg),
		tools_brand.CreateListbrandTool(cfg),
		tools_brand.CreatePostbrandTool(cfg),
		tools_category.CreateGetbyidTool(cfg),
		tools_product.CreateGetproductqueryTool(cfg),
		tools_product.CreateGetproductdescriptionTool(cfg),
		tools_product.CreatePutproductdescriptionTool(cfg),
		tools_category.CreateGetcategorytreeTool(cfg),
		tools_category.CreateUpdatecategorytreeTool(cfg),
		tools_product.CreateGetproductTool(cfg),
		tools_product.CreatePutproductTool(cfg),
	}
}
