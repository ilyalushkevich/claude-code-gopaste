package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gopaste/internal/service"
)

type APIHandler struct {
	svc service.PasteService
}

func NewAPIHandler(svc service.PasteService) *APIHandler {
	return &APIHandler{svc: svc}
}

type createAPIRequest struct {
	Title     string `json:"title"`
	Content   string `json:"content" binding:"required"`
	Language  string `json:"language"`
	Expiry    string `json:"expiry"`
	IsPrivate bool   `json:"is_private"`
}

func (h *APIHandler) CreatePaste(c *gin.Context) {
	var req createAPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	paste, err := h.svc.CreatePaste(c.ClientIP(), service.CreateRequest{
		Title:     req.Title,
		Content:   req.Content,
		Language:  req.Language,
		Expiry:    req.Expiry,
		IsPrivate: req.IsPrivate,
	})
	if err != nil {
		c.AbortWithStatusJSON(service.StatusCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, paste)
}

func (h *APIHandler) GetPaste(c *gin.Context) {
	paste, err := h.svc.GetPaste(c.Param("slug"))
	if err != nil {
		c.AbortWithStatusJSON(service.StatusCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, paste)
}

func (h *APIHandler) DeletePaste(c *gin.Context) {
	if err := h.svc.DeletePaste(c.Param("slug")); err != nil {
		c.AbortWithStatusJSON(service.StatusCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
