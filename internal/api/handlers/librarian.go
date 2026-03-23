package handlers

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/librarian"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type LibrarianHandler struct {
	service *librarian.Service
}

func NewLibrarianHandler(service *librarian.Service) *LibrarianHandler {
	return &LibrarianHandler{
		service: service,
	}
}

// ==================== Users ====================

func (h *LibrarianHandler) SearchUsers(c *gin.Context) {
	query := c.Query("q")
	role := c.Query("role")

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	ctx := context.Background()
	res, err := h.service.SearchUsers(ctx, schoolIDVal.(uuid.UUID), query, role)
	if err != nil {
		util.InternalServerError(c, "Failed to search users", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Users searched successfully", res)
}

// ==================== Categories ====================

func (h *LibrarianHandler) CreateCategory(c *gin.Context) {
	var req librarian.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	ctx := context.Background()
	res, err := h.service.CreateCategory(ctx, schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create category", err)
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Category created successfully", res)
}

func (h *LibrarianHandler) ListCategories(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	ctx := context.Background()
	res, err := h.service.ListCategories(ctx, schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch categories", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Categories fetched successfully", res)
}

func (h *LibrarianHandler) UpdateCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid category ID", err)
		return
	}

	var req librarian.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	res, err := h.service.UpdateCategory(ctx, id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update category", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Category updated successfully", res)
}

func (h *LibrarianHandler) DeleteCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid category ID", err)
		return
	}

	ctx := context.Background()
	err = h.service.DeleteCategory(ctx, id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete category", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Category deleted successfully", nil)
}

// ==================== Resources ====================

func (h *LibrarianHandler) CreateResource(c *gin.Context) {
	var req librarian.CreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	librarianIDVal, _ := c.Get(middleware.UserIDKey)

	ctx := context.Background()
	res, err := h.service.CreateResource(ctx, schoolIDVal.(uuid.UUID), librarianIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Resource created successfully", res)
}

func (h *LibrarianHandler) ListResources(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)

	categoryIDStr := c.Query("category_id")
	var categoryID *uuid.UUID
	if categoryIDStr != "" {
		id, err := uuid.Parse(categoryIDStr)
		if err == nil {
			categoryID = &id
		}
	}

	rType := c.Query("type")
	var rTypePtr *string
	if rType != "" {
		rTypePtr = &rType
	}

	status := c.Query("status")
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	query := c.Query("query")
	var queryPtr *string
	if query != "" {
		queryPtr = &query
	}

	ctx := context.Background()
	res, err := h.service.ListResources(ctx, schoolIDVal.(uuid.UUID), categoryID, rTypePtr, statusPtr, queryPtr)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch resources", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resources fetched successfully", res)
}

func (h *LibrarianHandler) GetResource(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid resource ID", err)
		return
	}

	ctx := context.Background()
	res, err := h.service.GetResource(ctx, id)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource fetched successfully", res)
}

func (h *LibrarianHandler) UpdateResource(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid resource ID", err)
		return
	}

	var req librarian.UpdateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	librarianIDVal, _ := c.Get(middleware.UserIDKey)

	ctx := context.Background()
	res, err := h.service.UpdateResource(ctx, id, librarianIDVal.(uuid.UUID), schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to update resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource updated successfully", res)
}

func (h *LibrarianHandler) DeleteResource(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid resource ID", err)
		return
	}

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	librarianIDVal, _ := c.Get(middleware.UserIDKey)

	ctx := context.Background()
	err = h.service.DeleteResource(ctx, id, librarianIDVal.(uuid.UUID), schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to delete resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource deleted successfully", nil)
}

// ==================== Borrowing ====================

func (h *LibrarianHandler) BorrowResource(c *gin.Context) {
	var req librarian.CreateBorrowingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	librarianIDVal, _ := c.Get(middleware.UserIDKey)

	log.Printf("Borrow request received: UserID=%s, ResourceID=%s, LibrarianID=%s, SchoolID=%s", req.UserID, req.ResourceID, librarianIDVal.(uuid.UUID), schoolIDVal.(uuid.UUID))

	ctx := context.Background()
	res, err := h.service.BorrowResource(ctx, schoolIDVal.(uuid.UUID), librarianIDVal.(uuid.UUID), req)
	if err != nil {
		log.Printf("Borrow request failed: %v", err)
		if err == librarian.ErrResourceUnavailable || err == librarian.ErrDuplicateBorrowing {
			util.BadRequestError(c, err.Error(), err)
			return
		}
		util.InternalServerError(c, "Failed to borrow resource", err)
		return
	}

	log.Printf("Borrow request successful: BorrowingID=%s", res.ID)
	util.SuccessResponse(c, http.StatusOK, "Resource borrowed successfully", res)
}

func (h *LibrarianHandler) ReturnResource(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid borrowing ID", err)
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}
	_ = c.ShouldBindJSON(&req)

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	librarianIDVal, _ := c.Get(middleware.UserIDKey)

	ctx := context.Background()
	res, err := h.service.ReturnResource(ctx, id, librarianIDVal.(uuid.UUID), schoolIDVal.(uuid.UUID), req.Notes)
	if err != nil {
		util.InternalServerError(c, "Failed to return resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource returned successfully", res)
}

func (h *LibrarianHandler) ListBorrowings(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)

	userIDStr := c.Query("user_id")
	var userID *uuid.UUID
	if userIDStr != "" {
		id, err := uuid.Parse(userIDStr)
		if err == nil {
			userID = &id
		}
	}

	status := c.Query("status")
	// Debug logging
	var uid string
	if userID != nil {
		uid = userID.String()
	} else {
		uid = "nil"
	}
	log.Printf("ListBorrowings Request: SchoolID=%s, UserID=%s", schoolIDVal.(uuid.UUID).String(), uid)

	var statusPtr *string
	if status != "" && status != "all" {
		statusPtr = &status
	}
	ctx := c.Request.Context()

	res, err := h.service.ListBorrowings(ctx, schoolIDVal.(uuid.UUID), userID, statusPtr)
	if err != nil {
		log.Printf("ListBorrowings failed: %v", err)
		util.InternalServerError(c, "Failed to fetch borrowings", err)
		return
	}

	log.Printf("ListBorrowings found %d records", len(res))
	util.SuccessResponse(c, http.StatusOK, "Borrowings fetched successfully", res)
}

func (h *LibrarianHandler) GetOverdueResources(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	ctx := context.Background()
	res, err := h.service.GetOverdueResources(ctx, schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch overdue resources", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Overdue resources fetched successfully", res)
}

// ==================== Reports \u0026 Logs ====================

func (h *LibrarianHandler) GetInventoryReport(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	ctx := context.Background()
	res, err := h.service.GetInventoryReport(ctx, schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch inventory report", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Inventory report fetched successfully", res)
}

func (h *LibrarianHandler) ListAuditLogs(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	ctx := context.Background()
	res, err := h.service.ListAuditLogs(ctx, schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch audit logs", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Audit logs fetched successfully", res)
}
