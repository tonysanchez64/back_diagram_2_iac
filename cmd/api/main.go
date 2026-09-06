package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/tonysanchez64/diagram2iac/docs"
	"github.com/tonysanchez64/diagram2iac/internal/config"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database"
	"github.com/tonysanchez64/diagram2iac/internal/deployer"
	"github.com/tonysanchez64/diagram2iac/internal/deployer/aws/cfn"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator/provider/static"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/logger"
	"github.com/tonysanchez64/diagram2iac/internal/middleware"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/gorm"
)

// @title Diagram2IaC API
// @version 1.0
// @description API Server for Diagram2IaC visual AWS cloud design & deployment tool.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load centralized configuration
	cfg := config.Load()

	// Initialize structured logger instance
	log := logger.New(cfg.Env)

	encryptor, err := crypto.NewAESGCMEncryptor(cfg.EncryptionKey)
	if err != nil {
		log.Error("❌ Failed to initialize encryptor", "error", err)
		os.Exit(1)
	}

	gin.SetMode(cfg.GinMode)

	// Connect to Database passing config and logger
	db := database.InitDB(cfg, log)

	// Initialize Repositories
	projectRepo, diagramRepo, targetRepo, deploymentRepo := initRepositories(db, encryptor)

	// Initialize Rule Provider
	ruleProvider := setupRuleProvider()

	// Initialize Validator
	validator := validator.NewValidationEngine(ruleProvider)

	// Initialize Deployer Router
	awsDeployer := cfn.NewCfnDeployer()
	deployerRouter := deployer.NewDeployerRouter(awsDeployer)

	// Initialize Services
	projectService, diagramService, targetService, deploymentService := initServices(projectRepo, diagramRepo, targetRepo, deploymentRepo, deployerRouter, validator, log)

	// Initialize Handlers passing injected logger
	projectHandler, diagramHandler, targetHandler, deploymentHandler := initHandlers(projectService, diagramService, targetService, deploymentService, log)

	// Initialize Auth Middleware with Zitadel JWKS
	authConfig := middleware.AuthConfig{
		JwksURL:          cfg.ZitadelJwksURL,
		ExpectedIssuer:   cfg.ZitadelIssuer,
		ExpectedAudience: cfg.ZitadelAudience,
	}
	authInitCtx, authCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer authCancel()
	authMw, err := middleware.NewAuthMiddleware(authInitCtx, authConfig, log)
	if err != nil {
		log.Error("❌ Critical security error: Failed to initialize Zitadel JWKS (fail-closed)", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Create Gin Router and define Routes
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With", "Cache-Control"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	setupRoutes(r, authMw, projectHandler, diagramHandler, targetHandler, deploymentHandler)

	// Configure HTTP Server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Start Server in a separate Goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("❌ Error starting the server", "error", err)
			os.Exit(1)
		}
	}()

	log.Info("🚀 Server running", "url", "http://localhost:"+cfg.Port)

	// Wait for signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("⏳ Shutting down server gracefully...")

	// Shutdown context with 5s timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("❌ Server forced to shutdown", "error", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		log.Info("💾 Closing database connections...")
		sqlDB.Close()
	}

	log.Info("👋 Server exiting")
}

// initRepositories instantiates repositories for projects, diagrams, targets, and deployments.
func initRepositories(db *gorm.DB, encryptor crypto.Encryptor) (*repository.GormProjectRepo, *repository.GormDiagramRepo, *repository.GormTargetRepo, *repository.GormDeploymentRepo) {
	projectRepo := repository.NewGormProjectRepo(db)
	diagramRepo := repository.NewGormDiagramRepo(db)
	targetRepo := repository.NewGormTargetRepo(db, encryptor)
	deploymentRepo := repository.NewGormDeploymentRepo(db)
	return projectRepo, diagramRepo, targetRepo, deploymentRepo
}

// initServices instantiates services using repositories.
func initServices(projectRepo services.ProjectRepository, diagramRepo services.DiagramRepository, targetRepo services.TargetRepository, deploymentRepo services.DeploymentRepository, deployerFactory services.DeployerFactory, diagramValidator services.DiagramValidator, log *slog.Logger) (*services.ProjectService, *services.DiagramService, *services.TargetService, *services.DeploymentService) {
	projectService := services.NewProjectService(projectRepo)
	targetService := services.NewTargetService(targetRepo)
	diagramService := services.NewDiagramService(diagramRepo, projectService, targetService, diagramValidator)
	deploymentService := services.NewDeploymentService(deploymentRepo, deployerFactory, diagramService, targetService, log)
	return projectService, diagramService, targetService, deploymentService
}

// initHandlers instantiates handlers using services and injected logger.
func initHandlers(projectService handlers.ProjectService, diagramService handlers.DiagramService, targetService handlers.TargetService, deploymentService handlers.DeploymentService, log *slog.Logger) (*handlers.ProjectHandler, *handlers.DiagramHandler, *handlers.TargetHandler, *handlers.DeploymentHandler) {
	projectHandler := handlers.NewProjectHandler(projectService, log)
	diagramHandler := handlers.NewDiagramHandler(diagramService, log)
	targetHandler := handlers.NewTargetHandler(targetService, log)
	deploymentHandler := handlers.NewDeploymentHandler(deploymentService, log)
	return projectHandler, diagramHandler, targetHandler, deploymentHandler
}

// setupRoutes maps routes groups to their handlers.
func setupRoutes(r *gin.Engine, authMw *middleware.AuthMiddleware, projectHandler *handlers.ProjectHandler, diagramHandler *handlers.DiagramHandler, targetHandler *handlers.TargetHandler, deploymentHandler *handlers.DeploymentHandler) {
	// Register Swagger UI handler at /swagger/*any
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	api.Use(authMw.RequireAuth())
	{
		// Project Routes
		projects := api.Group("/projects")
		{
			projects.POST("", projectHandler.Create)                         // POST /api/v1/projects
			projects.GET("", projectHandler.List)                           // GET /api/v1/projects
			projects.GET("/:project_id", projectHandler.GetByID)             // GET /api/v1/projects/:project_id
			projects.PATCH("/:project_id", projectHandler.UpdateMetadata)    // PATCH /api/v1/projects/:project_id
			projects.DELETE("/:project_id", projectHandler.Delete)           // DELETE /api/v1/projects/:project_id
		}

		// Diagram Routes associated with a Project
		diagrams := api.Group("/projects/:project_id/diagrams")
		{
			diagrams.POST("", diagramHandler.Create)                        // POST /api/v1/projects/:project_id/diagrams
			diagrams.GET("", diagramHandler.ListByProjectID)                // GET /api/v1/projects/:project_id/diagrams
			diagrams.GET("/:diagram_id", diagramHandler.GetByID)            // GET /api/v1/projects/:project_id/diagrams/:diagram_id
			diagrams.PATCH("/:diagram_id", diagramHandler.UpdateMetadata)   // PATCH /api/v1/projects/:project_id/diagrams/:diagram_id
			diagrams.PUT("/:diagram_id/data", diagramHandler.SaveData)       // PUT /api/v1/projects/:project_id/diagrams/:diagram_id/data
			diagrams.PUT("/:diagram_id/validate", diagramHandler.ValidateData) // PUT /api/v1/projects/:project_id/diagrams/:diagram_id/validate
			diagrams.DELETE("/:diagram_id", diagramHandler.Delete)          // DELETE /api/v1/projects/:project_id/diagrams/:diagram_id
		}

		// Target Routes
		targets := api.Group("/targets")
		{
			targets.POST("", targetHandler.Create)                            // POST /api/v1/targets
			targets.GET("", targetHandler.List)                              // GET /api/v1/targets
			targets.GET("/:id", targetHandler.GetByID)                        // GET /api/v1/targets/:id
			targets.PUT("/:id", targetHandler.Update)                         // PUT /api/v1/targets/:id
			targets.POST("/:id/rotate-credentials", targetHandler.RotateCredentials) // POST /api/v1/targets/:id/rotate-credentials
			targets.DELETE("/:id", targetHandler.Delete)                      // DELETE /api/v1/targets/:id
		}

		// Deployment Routes
		deployments := api.Group("/projects/:project_id/diagrams/:diagram_id/deployments")
		{
			deployments.POST("", deploymentHandler.Deploy)                                  // POST /api/v1/projects/:project_id/diagrams/:diagram_id/deployments
			deployments.GET("", deploymentHandler.ListByDiagramID)                          // GET /api/v1/projects/:project_id/diagrams/:diagram_id/deployments
			deployments.GET("/:deployment_id", deploymentHandler.GetByID)                  // GET /api/v1/projects/:project_id/diagrams/:diagram_id/deployments/:deployment_id
			deployments.GET("/:deployment_id/status", deploymentHandler.SyncStatus)         // GET /api/v1/projects/:project_id/diagrams/:diagram_id/deployments/:deployment_id/status
			deployments.POST("/:deployment_id/cancel", deploymentHandler.Cancel)            // POST /api/v1/projects/:project_id/diagrams/:diagram_id/deployments/:deployment_id/cancel
			deployments.POST("/:deployment_id/destroy", deploymentHandler.Destroy)          // POST /api/v1/projects/:project_id/diagrams/:diagram_id/deployments/:deployment_id/destroy
			deployments.GET("/:deployment_id/logs", deploymentHandler.Logs)                 // GET /api/v1/projects/:project_id/diagrams/:diagram_id/deployments/:deployment_id/logs
		}
	}
}

// setupRuleProvider sets up the rule provider for the validator.
func setupRuleProvider() validator.RuleProvider {
	return static.NewStaticProvider()
}