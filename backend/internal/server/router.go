package server

import (
	"log/slog"
	"net/http"

	"hr-app/internal/config"
	"hr-app/internal/handlers"
	"hr-app/internal/middleware"
	"hr-app/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool, logger *slog.Logger, cors config.CORSConfig) *gin.Engine {
	employeeRepo := repository.NewEmployeeRepository(pool)
	departmentRepo := repository.NewDepartmentRepository(pool)
	employeeHandler := handlers.NewEmployeeHandler(employeeRepo, logger)
	departmentHandler := handlers.NewDepartmentHandler(departmentRepo, logger)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.CORS(cors))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api")
	{
		employees := api.Group("/employees")
		{
			employees.GET("", employeeHandler.List)
			employees.GET("/:id", employeeHandler.Get)
			employees.POST("", employeeHandler.Create)
			employees.PUT("/:id", employeeHandler.Update)
			employees.DELETE("/:id", employeeHandler.Delete)
		}

		departments := api.Group("/departments")
		{
			departments.GET("", departmentHandler.List)
			departments.GET("/:id", departmentHandler.Get)
			departments.POST("", departmentHandler.Create)
			departments.PUT("/:id", departmentHandler.Update)
			departments.DELETE("/:id", departmentHandler.Delete)
		}
	}

	return router
}
