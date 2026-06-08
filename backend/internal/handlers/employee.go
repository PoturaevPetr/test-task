package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"hr-app/internal/models"
	"hr-app/internal/repository"

	"github.com/gin-gonic/gin"
)

type EmployeeHandler struct {
	repo   *repository.EmployeeRepository
	logger *slog.Logger
}

func NewEmployeeHandler(repo *repository.EmployeeRepository, logger *slog.Logger) *EmployeeHandler {
	return &EmployeeHandler{repo: repo, logger: logger}
}

func (h *EmployeeHandler) List(c *gin.Context) {
	employees, err := h.repo.List(c.Request.Context())
	if err != nil {
		h.logger.Error("failed to list employees", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list employees"})
		return
	}
	c.JSON(http.StatusOK, employees)
}

func (h *EmployeeHandler) Get(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid employee id"})
		return
	}

	employee, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
			return
		}
		h.logger.Error("failed to get employee", "error", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get employee"})
		return
	}
	c.JSON(http.StatusOK, employee)
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	var input models.EmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	employee, err := h.repo.Create(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidDepartment) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "one or more departments not found"})
			return
		}
		h.logger.Error("failed to create employee", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create employee"})
		return
	}
	c.JSON(http.StatusCreated, employee)
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid employee id"})
		return
	}

	var input models.EmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	employee, err := h.repo.Update(c.Request.Context(), id, input)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
			return
		}
		if errors.Is(err, repository.ErrInvalidDepartment) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "one or more departments not found"})
			return
		}
		h.logger.Error("failed to update employee", "error", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update employee"})
		return
	}
	c.JSON(http.StatusOK, employee)
}

func (h *EmployeeHandler) Delete(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid employee id"})
		return
	}

	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
			return
		}
		h.logger.Error("failed to delete employee", "error", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete employee"})
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
