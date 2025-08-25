package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// Metadata represents the Metadata schema from the OpenAPI specification
type Metadata struct {
	From int `json:"from"` // The first page of the interval of the brand list.
	Orderby string `json:"orderBy"` // The order that the list is displayed. You can select `name`, or `updated_at` to select the order criteria. Then you can add `,` , `asc` or `desc` to define the brands order.
	To int `json:"to"` // The last page of the interval of the brand list.
	Total int `json:"total"` // Total of brands on the list.
}

// GetProductDescription200response represents the GetProductDescription200response schema from the OpenAPI specification
type GetProductDescription200response struct {
	Updatedat string `json:"updatedAt"` // Last date when the brand was updated.
	Createdat string `json:"createdAt"` // Date when the brand was created.
	Productid string `json:"productId"` // Product's unique identifier number.
}

// Attributesinner represents the Attributesinner schema from the OpenAPI specification
type Attributesinner struct {
	Name string `json:"name"` // Attribute name.
	Value string `json:"value"` // Attribute value.
}

// PutBrandrequest represents the PutBrandrequest schema from the OpenAPI specification
type PutBrandrequest struct {
	Id string `json:"id"` // Brand unique identifier number.
	Isactive bool `json:"isActive"` // The condition defines if the brand is active (`true`) or inactive (`false`).
	Name string `json:"name"` // Brand Name.
}

// Dimensions represents the Dimensions schema from the OpenAPI specification
type Dimensions struct {
	Height float64 `json:"height"` // SKU height.
	Length float64 `json:"length"` // SKU length.
	Width float64 `json:"width"` // SKU width.
}

// Skusinner1 represents the Skusinner1 schema from the OpenAPI specification
type Skusinner1 struct {
	Externalid string `json:"externalId,omitempty"` // Unique reference code created to improve the store's organization. This is not a required field.
	Images []interface{} `json:"images"` // SKU's images IDs.
	Dimensions Dimensions `json:"dimensions"` // SKU dimensions.
	Manufacturercode string `json:"manufacturerCode,omitempty"` // SKU reference code in the store.
	Name string `json:"name,omitempty"` // SKU Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Weight int `json:"weight"` // SKU weight.
	Isactive bool `json:"isActive"` // If the SKU is active (`true`) or inactive (`false`).
	Specs []Specsinner `json:"specs"` // SKU specifications. This field is mandatory, but nullable if there is only one SKU.
	Ean string `json:"ean,omitempty"` // Unique SKU identification code (barcode), composed of up to 13 numeric characters.
	Id string `json:"id"` // SKU unique identifier number.
}

// GetProduct200response represents the GetProduct200response schema from the OpenAPI specification
type GetProduct200response struct {
	Skus []Skusinner2 `json:"skus"` // SKUs of the product.
	Images []Imagesinner `json:"images"` // Information of the images of the product.
	Attributes []Attributesinner `json:"attributes"` // Attributes of the product. Attributes are additional properties used to create site browsing filters.
	Brandid string `json:"brandId"` // Product's Brand unique identifier number.
	Createdat string `json:"createdAt"` // Date when the product was created.
	Id string `json:"id,omitempty"` // Product's unique identifier number.
	Status string `json:"status"` // Status of the product. Its values can be `active` or `inactive`.
	Taxcode string `json:"taxCode,omitempty"` // Product tax code.
	Updatedat string `json:"updatedAt"` // Last date when the product was updated.
	Categorynames []string `json:"categoryNames"` // Names of the product's categories, displayed in a path format.
	Name string `json:"name"` // Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Brandname string `json:"brandName"` // Name of the Brand associated with the product.
	Externalid string `json:"externalId,omitempty"` // Product reference unique identifier number in the store.
	Transportmodal string `json:"transportModal,omitempty"` // Transport modal of the product.
	Categoryids []string `json:"categoryIds"` // Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.
	Specs []Specsinner1 `json:"specs"` // Specifications that will differentiate the possible product SKUs.
	Origin string `json:"origin"` // Origin account of the product. It is not possible to alter products where the origin is `marketplace`.
	Slug string `json:"slug"` // Reference of the product in the URL of the store.
}

// ListSKU200response represents the ListSKU200response schema from the OpenAPI specification
type ListSKU200response struct {
	Metadata SearchSKU200responsemetadata `json:"_metadata,omitempty"` // Information about the organization and exhibition of the SKU list.
	Data []string `json:"data,omitempty"` // List with information about the SKU.
}

// CreateCategoryrequest represents the CreateCategoryrequest schema from the OpenAPI specification
type CreateCategoryrequest struct {
	Parentid string `json:"parentId"` // Parent category unique identifier number.
	Name string `json:"Name"` // Category name.
}

// PostBrand200response represents the PostBrand200response schema from the OpenAPI specification
type PostBrand200response struct {
	Createdat string `json:"createdAt,omitempty"` // Date when the brand was created.
	Id string `json:"id,omitempty"` // Brand unique identifier number.
	Isactive bool `json:"isActive,omitempty"` // The condition defines if the brand is active (`true`) or inactive (`false`).
	Name string `json:"name,omitempty"` // Brand Name.
	Updatedat string `json:"updatedAt,omitempty"` // Last date when the brand was updated.
}

// Childreninner1 represents the Childreninner1 schema from the OpenAPI specification
type Childreninner1 struct {
	Value Value2 `json:"value"` // Object with values of a children category.
}

// PostProductrequest represents the PostProductrequest schema from the OpenAPI specification
type PostProductrequest struct {
	Origin string `json:"origin"` // Origin account of the product. It is not possible to alter products where the origin is `marketplace`.
	Categoryids []string `json:"categoryIds"` // Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.
	Name string `json:"name"` // Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Taxcode string `json:"taxCode,omitempty"` // Product tax code.
	Attributes []Attributesinner `json:"attributes"` // Attributes of the product. Attributes are additional properties used to create site browsing filters.
	Brandid string `json:"brandId"` // Product's Brand unique identifier number.
	Skus []Skusinner `json:"skus"` // SKUs of the product.
	Slug string `json:"slug"` // Reference of the product in the URL of the store.
	Specs []Specsinner1 `json:"specs"` // Specifications that will differentiate the possible product SKUs.
	Status string `json:"status"` // Status of the product. Its values can be `active` or `inactive`.
	Transportmodal string `json:"transportModal,omitempty"` // Transport modal of the product.
	Description string `json:"description,omitempty"` // Description of the primary information related to the product. A simple and easy-to-understand summary for the customer.
	Externalid string `json:"externalId,omitempty"` // Product reference unique identifier number in the store.
	Images []Imagesinner `json:"images"` // Information of the images of the product.
}

// SearchSKU200responsedatainner represents the SearchSKU200responsedatainner schema from the OpenAPI specification
type SearchSKU200responsedatainner struct {
	Externalid string `json:"externalId,omitempty"` // Unique identifier number of the association of the SKU with a Franchise Account.
	Id string `json:"id,omitempty"` // SKU unique identifier number.
	Productid string `json:"productId,omitempty"` // Product unique identifier number.
}

// ListBrand200response represents the ListBrand200response schema from the OpenAPI specification
type ListBrand200response struct {
	Data []Datainner `json:"data"` // List with information about the store's brands.
	Metadata Metadata `json:"_metadata"` // Information about the organization and exhibition of the brand list.
}

// UpdateCategoryTreerequest represents the UpdateCategoryTreerequest schema from the OpenAPI specification
type UpdateCategoryTreerequest struct {
	Roots []Rootsinner `json:"roots"` // List of all categories of the store.
}

// SearchSKU200response represents the SearchSKU200response schema from the OpenAPI specification
type SearchSKU200response struct {
	Data []SearchSKU200responsedatainner `json:"data,omitempty"` // List with information about the SKU.
	Metadata SearchSKU200responsemetadata `json:"_metadata,omitempty"` // Information about the organization and exhibition of the SKU list.
}

// Skusinner2 represents the Skusinner2 schema from the OpenAPI specification
type Skusinner2 struct {
	Id string `json:"id"` // SKU unique identifier number.
	Images []interface{} `json:"images"` // SKU's images IDs.
	Isactive bool `json:"isActive"` // If the SKU is active (`true`) or inactive (`false`).
	Ean string `json:"ean,omitempty"` // Unique SKU identification code (barcode), composed of up to 13 numeric characters.
	Weight int `json:"weight"` // SKU weight.
	Specs []Specsinner `json:"specs"` // SKU specifications. This field is mandatory, but nullable if there is only one SKU.
	Externalid string `json:"externalId,omitempty"` // Unique reference code created to improve the store's organization. This is not a required field.
	Manufacturercode string `json:"manufacturerCode,omitempty"` // SKU reference code in the store.
	Dimensions Dimensions `json:"dimensions"` // SKU dimensions.
}

// Value represents the Value schema from the OpenAPI specification
type Value struct {
	Id string `json:"id"` // Children category unique identifier number.
	Isactive bool `json:"isActive"` // The condition defines if the children category is active (`true`) or inactive (`false`).
	Name string `json:"name"` // Children category Name.
}

// Value1 represents the Value1 schema from the OpenAPI specification
type Value1 struct {
	Isactive bool `json:"isActive"` // The condition defines if the category is active (`true`) or inactive (`false`).
	Name string `json:"name"` // Category Name.
	Id string `json:"id"` // Category unique identifier number.
}

// PostProduct200response represents the PostProduct200response schema from the OpenAPI specification
type PostProduct200response struct {
	Slug string `json:"slug"` // Reference of the product in the URL of the store.
	Specs []Specsinner1 `json:"specs"` // Specifications that will differentiate the possible product SKUs.
	Skus []Skusinner1 `json:"skus"` // SKUs of the product.
	Attributes []Attributesinner `json:"attributes"` // Attributes of the product. Attributes are additional properties used to create site browsing filters.
	Brandid string `json:"brandId"` // Product's Brand unique identifier number.
	Externalid string `json:"externalId,omitempty"` // Product reference unique identifier number in the store.
	Categoryids []string `json:"categoryIds"` // Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.
	Id string `json:"id,omitempty"` // Product's unique identifier number.
	Origin string `json:"origin"` // Origin account of the product. It is not possible to alter products where the origin is `marketplace`.
	Taxcode string `json:"taxCode,omitempty"` // Product tax code.
	Createdat string `json:"createdAt"` // Date when the product was created.
	Images []Imagesinner `json:"images"` // Information of the images of the product.
	Brandname string `json:"brandName"` // Name of the Brand associated with the product.
	Name string `json:"name"` // Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Categorynames []string `json:"categoryNames"` // Names of the product's categories, displayed in a path format.
	Status string `json:"status"` // Status of the product. Its values can be `active` or `inactive`.
	Updatedat string `json:"updatedAt"` // Last date when the product was updated.
	Transportmodal string `json:"transportModal,omitempty"` // Transport modal of the product.
}

// SearchSKU200responsemetadata represents the SearchSKU200responsemetadata schema from the OpenAPI specification
type SearchSKU200responsemetadata struct {
	From int `json:"from,omitempty"` // The first page of the interval of the SKU list.
	To int `json:"to,omitempty"` // The last page of the interval of the SKU list.
	Total int `json:"total,omitempty"` // Total of SKUs on the list.
}

// GetCategoryTree200response represents the GetCategoryTree200response schema from the OpenAPI specification
type GetCategoryTree200response struct {
	Createdat string `json:"createdAt,omitempty"` // Date when the category tree was created.
	Roots []Rootsinner `json:"roots"` // List of all categories of the store.
	Updatedat string `json:"updatedAt,omitempty"` // Last date when the category tree was updated.
}

// Skusinner3 represents the Skusinner3 schema from the OpenAPI specification
type Skusinner3 struct {
	Dimensions Dimensions `json:"dimensions"` // SKU dimensions.
	Ean string `json:"ean,omitempty"` // Unique SKU identification code (barcode), composed of up to 13 numeric characters.
	Id string `json:"id,omitempty"` // SKU unique identifier number. Do not include this field when adding a new SKU, only when editing existing SKUs.
	Images []interface{} `json:"images"` // SKU's images IDs.
	Externalid string `json:"externalId,omitempty"` // Unique reference code created to improve the store's organization. This is not a required field.
	Specs []Specsinner `json:"specs"` // SKU specifications. This field is mandatory, but nullable if there is only one SKU.
	Weight int `json:"weight"` // SKU weight.
	Name string `json:"name,omitempty"` // SKU Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Isactive bool `json:"isActive"` // Defines if the SKU is active (`true`) or inactive (`false`).
	Manufacturercode string `json:"manufacturerCode,omitempty"` // SKU reference code in the store.
}

// PutProductDescriptionrequest represents the PutProductDescriptionrequest schema from the OpenAPI specification
type PutProductDescriptionrequest struct {
	Description string `json:"description"` // Product description.
	Productid string `json:"productId"` // Product's unique identifier number.
}

// Getbyid200response represents the Getbyid200response schema from the OpenAPI specification
type Getbyid200response struct {
	Children []Childreninner1 `json:"children"` // List of all children categories of the parent category.
	Value Value1 `json:"value"` // Object with values of a category.
}

// PutProductrequest represents the PutProductrequest schema from the OpenAPI specification
type PutProductrequest struct {
	Status string `json:"status"` // Status of the product. Its values can be `active` or `inactive`.
	Brandid string `json:"brandId"` // Product's Brand unique identifier number.
	Skus []Skusinner3 `json:"skus"` // SKUs of the product.
	Taxcode string `json:"taxCode,omitempty"` // Product tax code.
	Attributes []Attributesinner `json:"attributes"` // Attributes of the product. Attributes are additional properties used to create site browsing filters.
	Categoryids []string `json:"categoryIds"` // Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.
	Externalid string `json:"externalId,omitempty"` // Product reference unique identifier number in the store.
	Id string `json:"id,omitempty"` // Product's unique identifier number.
	Transportmodal string `json:"transportModal,omitempty"` // Transport modal of the product.
	Name string `json:"name"` // Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Origin string `json:"origin"` // Origin account of the product. It is not possible to alter products where the origin is `marketplace`.
	Slug string `json:"slug"` // Reference of the product in the URL of the store.
	Images []Imagesinner `json:"images"` // Information of the images of the product.
	Specs []Specsinner1 `json:"specs"` // Specifications that will differentiate the possible product SKUs.
}

// GetProductQuery200response represents the GetProductQuery200response schema from the OpenAPI specification
type GetProductQuery200response struct {
	Brandname string `json:"brandName"` // Name of the Brand associated with the product.
	Name string `json:"name"` // Product Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Taxcode string `json:"taxCode,omitempty"` // Product tax code.
	Brandid string `json:"brandId"` // Product's Brand unique identifier number.
	Status string `json:"status"` // Status of the product. Its values can be `active` or `inactive`.
	Skus []Skusinner2 `json:"skus"` // SKUs of the product.
	Transportmodal string `json:"transportModal,omitempty"` // Transport modal of the product.
	Externalid string `json:"externalId,omitempty"` // Product reference unique identifier number in the store.
	Slug string `json:"slug"` // Reference of the product in the URL of the store.
	Categorynames []string `json:"categoryNames"` // Names of the product's categories, displayed in a path format.
	Categoryids []string `json:"categoryIds"` // Product's Categories unique identifier numbers. It can have multiples IDs for each Category and Subcategories.
	Specs []Specsinner1 `json:"specs"` // Specifications that will differentiate the possible product SKUs.
	Createdat string `json:"createdAt"` // Date when the product was created.
	Attributes []Attributesinner `json:"attributes"` // Attributes of the product. Attributes are additional properties used to create site browsing filters.
	Id string `json:"id,omitempty"` // Product's unique identifier number.
	Origin string `json:"origin"` // Origin account of the product. It is not possible to alter products where the origin is `marketplace`.
	Images []Imagesinner `json:"images"` // Information of the images of the product.
	Updatedat string `json:"updatedAt"` // Last date when the product was updated.
}

// Rootsinner represents the Rootsinner schema from the OpenAPI specification
type Rootsinner struct {
	Children []Childreninner `json:"children"` // List of all children categories of the parent category.
	Value Value1 `json:"value"` // Object with values of a category.
}

// Value2 represents the Value2 schema from the OpenAPI specification
type Value2 struct {
	Id string `json:"id"` // Children category unique identifier number.
	Isactive bool `json:"isActive"` // The condition defines if the children category is active (`true`) or inactive (`false`).
	Name string `json:"name"` // Children category Name.
}

// Skusinner represents the Skusinner schema from the OpenAPI specification
type Skusinner struct {
	Externalid string `json:"externalId,omitempty"` // Unique reference code created to improve the store's organization. This is not a required field.
	Isactive bool `json:"isActive"` // If the SKU is active (`true`) or inactive (`false`).
	Ean string `json:"ean,omitempty"` // Unique SKU identification code (barcode), composed of up to 13 numeric characters.
	Images []interface{} `json:"images"` // SKU's images IDs.
	Specs []Specsinner `json:"specs"` // SKU specifications. This field is mandatory, but nullable if there is only one SKU.
	Dimensions Dimensions `json:"dimensions"` // SKU dimensions.
	Manufacturercode string `json:"manufacturerCode,omitempty"` // SKU reference code in the store.
	Name string `json:"name"` // SKU Name. Use simple words and avoid other languages or complex writing. This field is essential for SEO and must respect the 150 character limit.
	Weight int `json:"weight"` // SKU weight.
}

// Childreninner represents the Childreninner schema from the OpenAPI specification
type Childreninner struct {
	Value Value `json:"value"` // Object with values of a children category.
}

// GetBrand200response represents the GetBrand200response schema from the OpenAPI specification
type GetBrand200response struct {
	Isactive bool `json:"isActive,omitempty"` // The condition defines if the brand is active (`true`) or inactive (`false`).
	Name string `json:"name,omitempty"` // Brand Name.
	Updatedat string `json:"updatedAt,omitempty"` // Last date when the brand was updated.
	Createdat string `json:"createdAt,omitempty"` // Date when the brand was created.
	Id string `json:"id,omitempty"` // Brand unique identifier number.
}

// Specsinner represents the Specsinner schema from the OpenAPI specification
type Specsinner struct {
	Name string `json:"name"` // SKU's specification name.
	Value string `json:"value"` // SKU's specification values.
}

// Specsinner1 represents the Specsinner1 schema from the OpenAPI specification
type Specsinner1 struct {
	Name string `json:"name"` // Specification name.
	Values []string `json:"values"` // Specification values.
}

// PostBrandrequest represents the PostBrandrequest schema from the OpenAPI specification
type PostBrandrequest struct {
	Isactive bool `json:"isActive"` // The condition defines if the brand is active (`true`) or inactive (`false`).
	Name string `json:"name"` // Brand Name.
}

// Imagesinner represents the Imagesinner schema from the OpenAPI specification
type Imagesinner struct {
	Alt string `json:"alt,omitempty"` // Image alternative description.
	Id string `json:"id"` // Image ID.
	Url string `json:"url"` // Image URL, which must be in the following format: `https://{accountName}.vtexassets.com/assets/{path}`, saved using the [Catalog Images app](https://developers.vtex.com/vtex-developer-docs/docs/vtex-catalog-images).
}

// Datainner represents the Datainner schema from the OpenAPI specification
type Datainner struct {
	Updatedat string `json:"updatedAt"` // Last date when the brand was updated.
	Createdat string `json:"createdAt"` // Date when the brand was created.
	Id string `json:"id"` // Brand unique identifier number.
	Isactive bool `json:"isActive"` // The condition defines if the brand is active (`true`) or inactive (`false`).
	Name string `json:"name"` // Brand Name.
}
