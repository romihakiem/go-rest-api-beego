package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/beego/beego/v2/server/web"

	"go-rest-api-beego/config"
	"go-rest-api-beego/middleware"
	"go-rest-api-beego/models"
	"go-rest-api-beego/utils"
)

type ItemController struct {
	web.Controller
}

type CreateItemRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Status      string  `json:"status"`
}

// Pakai pointer di UpdateItemRequest supaya bisa membedakan
// "field tidak dikirim" vs "field dikirim dengan nilai kosong/nol".
type UpdateItemRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Category    *string  `json:"category"`
	Price       *float64 `json:"price"`
	Stock       *int     `json:"stock"`
	Status      *string  `json:"status"`
}

// Create - POST /api/items (protected)
func (c *ItemController) Create() {
	userID, _, ok := middleware.RequireAuth(&c.Controller)
	if !ok {
		return
	}

	var req CreateItemRequest
	if err := json.NewDecoder(c.Ctx.Request.Body).Decode(&req); err != nil {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Item name is required")
		return
	}
	if req.Price < 0 || req.Stock < 0 {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Price and stock cannot be negative")
		return
	}
	if req.Category == "" {
		req.Category = "Umum"
	}

	status := models.StatusActive
	if req.Status == string(models.StatusInactive) {
		status = models.StatusInactive
	}

	item := models.Item{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Price:       req.Price,
		Stock:       req.Stock,
		Status:      status,
		OwnerID:     userID,
	}

	if err := config.DB.Create(&item).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to create item")
		return
	}

	config.DB.Preload("Owner").First(&item, item.ID)
	utils.Success(&c.Controller, http.StatusCreated, "Item created successfully", item)
}

// List - GET /api/items (public, dengan filter & pagination)
func (c *ItemController) List() {
	var items []models.Item
	query := config.DB.Model(&models.Item{}).Preload("Owner")

	if category := c.GetString("category"); category != "" {
		query = query.Where("category = ?", category)
	}
	if status := c.GetString("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if search := c.GetString("search"); search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	// Logika pagination ada di utils.ParsePagination / utils.BuildPagination
	// supaya bisa dipakai ulang di controller list lain.
	page, limit, offset := utils.ParsePagination(&c.Controller)

	var total int64
	query.Count(&total)

	if err := query.Offset(offset).Limit(limit).Order("id desc").Find(&items).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to fetch items")
		return
	}

	utils.Success(&c.Controller, http.StatusOK, "Items fetched successfully", map[string]interface{}{
		"items":      items,
		"pagination": utils.BuildPagination(page, limit, total),
	})
}

// Get - GET /api/items/:id (public)
func (c *ItemController) Get() {
	id := c.Ctx.Input.Param(":id")

	var item models.Item
	if err := config.DB.Preload("Owner").First(&item, id).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusNotFound, "Item not found")
		return
	}

	utils.Success(&c.Controller, http.StatusOK, "Item fetched successfully", item)
}

// Update - PUT /api/items/:id (protected, hanya owner atau admin)
func (c *ItemController) Update() {
	userID, role, ok := middleware.RequireAuth(&c.Controller)
	if !ok {
		return
	}

	id := c.Ctx.Input.Param(":id")

	var item models.Item
	if err := config.DB.First(&item, id).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusNotFound, "Item not found")
		return
	}

	if role != "admin" && item.OwnerID != userID {
		utils.Fail(&c.Controller, http.StatusForbidden, "You are not allowed to update this item")
		return
	}

	var req UpdateItemRequest
	if err := json.NewDecoder(c.Ctx.Request.Body).Decode(&req); err != nil {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		item.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		item.Description = *req.Description
	}
	if req.Category != nil && *req.Category != "" {
		item.Category = *req.Category
	}
	if req.Price != nil {
		if *req.Price < 0 {
			utils.Fail(&c.Controller, http.StatusBadRequest, "Price cannot be negative")
			return
		}
		item.Price = *req.Price
	}
	if req.Stock != nil {
		if *req.Stock < 0 {
			utils.Fail(&c.Controller, http.StatusBadRequest, "Stock cannot be negative")
			return
		}
		item.Stock = *req.Stock
	}
	if req.Status != nil && (*req.Status == string(models.StatusActive) || *req.Status == string(models.StatusInactive)) {
		item.Status = models.Status(*req.Status)
	}

	if err := config.DB.Save(&item).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to update item")
		return
	}

	config.DB.Preload("Owner").First(&item, item.ID)
	utils.Success(&c.Controller, http.StatusOK, "Item updated successfully", item)
}

// Delete - DELETE /api/items/:id (protected, hanya owner atau admin)
func (c *ItemController) Delete() {
	userID, role, ok := middleware.RequireAuth(&c.Controller)
	if !ok {
		return
	}

	id := c.Ctx.Input.Param(":id")

	var item models.Item
	if err := config.DB.First(&item, id).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusNotFound, "Item not found")
		return
	}

	if role != "admin" && item.OwnerID != userID {
		utils.Fail(&c.Controller, http.StatusForbidden, "You are not allowed to delete this item")
		return
	}

	if err := config.DB.Delete(&item).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to delete item")
		return
	}

	utils.Success(&c.Controller, http.StatusOK, "Item deleted successfully", nil)
}
