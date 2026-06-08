package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"hr-app/internal/models"
	"hr-app/internal/repository"

	"github.com/gin-gonic/gin"
)

type DepartmentHandler struct {
	repo   *repository.DepartmentRepository
	logger *slog.Logger
}

func NewDepartmentHandler(repo *repository.DepartmentRepository, logger *slog.Logger) *DepartmentHandler {
	return &DepartmentHandler{repo: repo, logger: logger}
}

func (h *DepartmentHandler) List(c *gin.Context) {
	departments, err := h.repo.List(c.Request.Context())
	if err != nil {
		h.logger.Error("failed to list departments", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list departments"})
		return
	}
	c.JSON(http.StatusOK, departments)
}

func (h *DepartmentHandler) Get(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid department id"})
		return
	}

	department, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "department not found"})
			return
		}
		h.logger.Error("failed to get department", "error", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get department"})
		return
	}
	c.JSON(http.StatusOK, department)
}

func (h *DepartmentHandler) Create(c *gin.Context) {
	var input models.DepartmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	department, err := h.repo.Create(c.Request.Context(), input)
	if err != nil {
		h.logger.Error("failed to create department", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create department"})
		return
	}
	c.JSON(http.StatusCreated, department)
}

func (h *DepartmentHandler) Update(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid department id"})
		return
	}

	var input models.DepartmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	department, err := h.repo.Update(c.Request.Context(), id, input)
	if err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "department not found"})
			return
		}
		h.logger.Error("failed to update department", "error", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update department"})
		return
	}
	c.JSON(http.StatusOK, department)
}

func (h *DepartmentHandler) Delete(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid department id"})
		return
	}

	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "department not found"})
			return
		}
		h.logger.Error("failed to delete department", "error", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete department"})
		return
	}
	c.Status(http.StatusNoContent)
}
