package http

import (
	"github.com/gin-gonic/gin"
	"github.com/iqbal2604/backend/internal/domain"
	"github.com/iqbal2604/backend/pkg/response"
)

type ItemHandler struct {
	itemUsecase domain.ItemUsecase
}

func NewItemHandler(itemUsecase domain.ItemUsecase) *ItemHandler {
	return &ItemHandler{itemUsecase: itemUsecase}
}

func (h *ItemHandler) RegisterRoutes(rg *gin.RouterGroup) {
	items := rg.Group("/items")
	{
		items.GET("", h.GetAll)
		items.GET("/:id", h.GetByID)
		items.POST("", h.Create)
		items.PUT("/:id", h.Update)
		items.DELETE("/:id", h.Delete)
	}
}

// GetAll godoc
// @Summary      Get all items
// @Description  Retrieve list of all items
// @Tags         items
// @Produce      json
// @Success      200  {object}  response.Response{data=[]domain.Item}
// @Failure      500  {object}  response.Response
// @Router       /items [get]
func (h *ItemHandler) GetAll(c *gin.Context) {
	items, err := h.itemUsecase.GetAll(c.Request.Context())
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, "Items retrieved successfully", items)
}

// GetByID godoc
// @Summary      Get item by ID
// @Description  Retrieve a single item by its UUID
// @Tags         items
// @Produce      json
// @Param        id   path      string  true  "Item ID (UUID)"
// @Success      200  {object}  response.Response{data=domain.Item}
// @Failure      404  {object}  response.Response
// @Router       /items/{id} [get]
func (h *ItemHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	item, err := h.itemUsecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, "Item retrieved successfully", item)
}

// Create godoc
// @Summary      Create a new item
// @Description  Create item with name and description
// @Tags         items
// @Accept       json
// @Produce      json
// @Param        body  body      domain.CreateItemRequest  true  "Item payload"
// @Success      201   {object}  response.Response{data=domain.Item}
// @Failure      400   {object}  response.Response
// @Failure      500   {object}  response.Response
// @Router       /items [post]
func (h *ItemHandler) Create(c *gin.Context) {
	var req domain.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	item, err := h.itemUsecase.Create(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Created(c, "Item created successfully", item)
}

// Update godoc
// @Summary      Update an item
// @Description  Update name or description of an existing item
// @Tags         items
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "Item ID (UUID)"
// @Param        body  body      domain.UpdateItemRequest  true  "Update payload"
// @Success      200   {object}  response.Response{data=domain.Item}
// @Failure      400   {object}  response.Response
// @Failure      404   {object}  response.Response
// @Router       /items/{id} [put]
func (h *ItemHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req domain.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	item, err := h.itemUsecase.Update(c.Request.Context(), id, req)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, "Item updated successfully", item)
}

// Delete godoc
// @Summary      Delete an item
// @Description  Permanently delete an item by ID
// @Tags         items
// @Produce      json
// @Param        id   path      string  true  "Item ID (UUID)"
// @Success      200  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Router       /items/{id} [delete]
func (h *ItemHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.itemUsecase.Delete(c.Request.Context(), id); err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, "Item deleted successfully", nil)
}
