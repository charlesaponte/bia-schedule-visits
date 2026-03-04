package router

import (
	ginRouter "github.com/biaenergy/bia-commons-go/gin"
	"github.com/biaenergy/bia-go-template-mvc/config"
	"github.com/biaenergy/bia-go-template-mvc/internal/controllers/rest"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// RouterConfig holds dependencies for router setup
type RouterConfig struct {
	Config         *config.Config
	UserController *rest.UserController
}

// SetupRouter initializes and configures the Gin router using bia-commons CreateRouter
func SetupRouter(cfg *RouterConfig) *gin.Engine {
	// Set Gin mode
	if cfg.Config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Use bia-commons CreateRouter (includes middlewares, health endpoint, etc.)
	// Note: For this template, we use publicGroup since we don't need authentication
	// In production, use apiGroup (with auth) or internalGroup (for microservices)
	router, _, _, publicGroup := ginRouter.CreateRouter(ginRouter.BiaRouterConfig{
		Production:           cfg.Config.App.Env == "production",
		DiscardDefaultWriter: false,
		PrefixPath:           cfg.Config.API.BasePath,
		SkipPaths:            []string{},
		SkipPathsAPM:         []string{},
	})

	// Swagger documentation (on root router)
	if cfg.Config.API.SwaggerEnabled {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// User routes (using publicGroup for this template - no auth required)
	// In production apps, use apiGroup for authenticated routes
	users := publicGroup.Group("/users")
	{
		users.POST("", cfg.UserController.Create)
		users.POST("/search", cfg.UserController.Search) // Advanced search with filters
		users.GET("", cfg.UserController.GetAll)
		users.GET("/:id", cfg.UserController.GetByID)
		users.PUT("/:id", cfg.UserController.Update)
		users.DELETE("/:id", cfg.UserController.Delete)
	}

	return router
}
