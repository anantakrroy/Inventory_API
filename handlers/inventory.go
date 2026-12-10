package handlers

import (
	"errors"
	"inventory_management/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type InventoryHandler struct {
	DB *gorm.DB
}

func NewInventoryHandler(db *gorm.DB) *InventoryHandler {
	return &InventoryHandler{DB: db}
}

// GetAllItems returns inventory items with optional filtering,
// sorting and pagination.
//
// @Summary Get all inventory items
// @Description Retrieve inventory items with pagination, filtering and sorting.
// @Tags Inventory
// @Produce json
// @Param limit query int false "Maximum number of items (1-100)" default(10)
// @Param offset query int false "Number of items to skip" default(0)
// @Param min_stock query int false "Minimum stock quantity"
// @Param name query string false "Search items by name"
// @Param sort_by query string false "Field to sort by" Enums(name,stock,price,id)
// @Param order query string false "Sort direction" Enums(asc,desc)
// @Success 200 {array} models.Item
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /inventory [get]
func (h *InventoryHandler) GetAllItems(c *gin.Context) {
	var items []models.Item

	// the database query
	query := h.DB.Model(&models.Item{})

	// FILTERING
	// Filter by minimum stock

	minStockStr := c.Query("min_stock")

	if minStockStr != "" {
		minStock, err := strconv.Atoi(minStockStr)

		if err != nil || minStock < 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "min_stock must be a non-negative integer",
			})
			return
		}

		query = query.Where("stock >= ?", minStock)
	}

	// Filter by item name
	name := strings.TrimSpace(c.Query("name"))

	if name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}

	// SORTING

	sortBy := c.DefaultQuery("sort_by", "id")
	sortOrder := strings.ToLower(c.DefaultQuery("order", "asc"))

	// Only allow explicitly approved sorting fields
	allowedSortFields := map[string]bool{
		"name":  true,
		"stock": true,
		"price": true,
		"id":    true,
	}

	if !allowedSortFields[sortBy] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid sort_by field. Allowed fields: name, stock, price",
		})
		return
	}

	if sortOrder != "asc" && sortOrder != "desc" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "order must be either asc or desc",
		})
		return
	}

	query = query.Order(sortBy + " " + sortOrder)

	// PAGINATION

	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)

	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Limit must be an integer between 1 and 100",
		})
		return
	}

	offset, err := strconv.Atoi(offsetStr)

	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Offset must be a non-negative integer",
		})
		return
	}

	query = query.Limit(limit).Offset(offset)

	// Query execution

	if err := query.Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve inventory items",
		})
		return
	}

	c.JSON(http.StatusOK, items)
}

// GetItemByID retrieves an inventory item using its UUID.
//
// @Summary Get inventory item by ID
// @Description Retrieve a single inventory item using its unique ID.
// @Tags Inventory
// @Produce json
// @Param id path string true "Inventory item UUID"
// @Success 200 {object} models.Item
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /inventory/{id} [get]
func (h *InventoryHandler) GetItemByID(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID format"})
		return
	}

	var item models.Item

	result := h.DB.First(&item, "id = ?", id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item not found"})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve inventory item"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// CreateItem adds a new item to the inventory.
//
// @Summary Create inventory item
// @Description Add a new item to the inventory. The server generates its UUID.
// @Tags Inventory
// @Accept json
// @Produce json
// @Param item body models.ItemRequest true "Inventory item details"
// @Success 201 {object} models.Item
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /inventory [post]
func (h *InventoryHandler) CreateItem(c *gin.Context) {
	var input models.ItemRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON request"})
		return
	}

	input.Name = strings.TrimSpace(input.Name)

	if input.Name == "" || input.Stock < 0 || input.Price < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name must not be empty, and stock and price must be non-negative"})
		return
	}

	item := models.Item{
		ID:    uuid.New().String(),
		Name:  input.Name,
		Stock: input.Stock,
		Price: input.Price,
	}

	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create inventory item"})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// UpdateItem modifies an existing inventory item.
//
// @Summary Update inventory item
// @Description Replace the editable fields of an existing inventory item.
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path string true "Inventory item UUID"
// @Param item body models.ItemRequest true "Updated inventory item details"
// @Success 200 {object} models.Item
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /inventory/{id} [put]
func (h *InventoryHandler) UpdateItem(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID format"})
		return
	}

	var item models.Item

	result := h.DB.First(&item, "id = ?", id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item not found"})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve inventory item"})
		return
	}

	var input models.ItemRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON request"})
		return
	}

	input.Name = strings.TrimSpace(input.Name)

	if input.Name == "" || input.Stock < 0 || input.Price < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name must not be empty, and stock and price must be non-negative"})
		return
	}

	result = h.DB.Model(&item).Updates(map[string]interface{}{
		"name":  input.Name,
		"stock": input.Stock,
		"price": input.Price,
	})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inventory item"})
		return
	}

	item.Name = input.Name
	item.Stock = input.Stock
	item.Price = input.Price

	c.JSON(http.StatusOK, item)
}

// DeleteItem removes an inventory item.
//
// @Summary Delete inventory item
// @Description Delete an existing inventory item using its UUID.
// @Tags Inventory
// @Produce json
// @Param id path string true "Inventory item UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /inventory/{id} [delete]
func (h *InventoryHandler) DeleteItem(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID format"})
		return
	}

	var item models.Item

	result := h.DB.First(&item, "id = ?", id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item not found"})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve inventory item"})
		return
	}

	if err := h.DB.Delete(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete inventory item"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Inventory item deleted successfully"})
}
