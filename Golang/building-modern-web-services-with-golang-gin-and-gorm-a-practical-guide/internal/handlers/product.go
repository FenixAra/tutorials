// Package handlers turns HTTP requests into service calls and results into JSON.
package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"example.com/shop/internal/dtos"
	"example.com/shop/internal/models"
	"example.com/shop/internal/services"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	svc *services.ProductService
}

func NewProductHandler(svc *services.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) List(c *gin.Context) {
	ps, err := h.svc.List(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dtos.ProductResponse, 0, len(ps))
	for _, p := range ps {
		out = append(out, dtos.FromModel(p))
	}
	c.JSON(http.StatusOK, out)
}

func (h *ProductHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	p, err := h.svc.Get(c.Request.Context(), id)
	reply(c, http.StatusOK, p, err)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req dtos.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: err.Error()})
		return
	}
	p, err := h.svc.Create(c.Request.Context(), req.Name, req.PricePaise)
	reply(c, http.StatusCreated, p, err)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dtos.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: err.Error()})
		return
	}
	p, err := h.svc.Update(c.Request.Context(), id, req.Name, req.PricePaise)
	reply(c, http.StatusOK, p, err)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: "id must be a positive number"})
		return 0, false
	}
	return uint(id), true
}

func reply(c *gin.Context, status int, p models.Product, err error) {
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(status, dtos.FromModel(p))
}

// fail maps service errors to status codes. Unknown errors become a 500
// and the real error goes to the log, not to the client.
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrNotFound):
		c.JSON(http.StatusNotFound, dtos.ErrorResponse{Error: "product not found"})
	case errors.Is(err, services.ErrNameTaken):
		c.JSON(http.StatusConflict, dtos.ErrorResponse{Error: err.Error()})
	default:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{Error: "internal error"})
	}
}
