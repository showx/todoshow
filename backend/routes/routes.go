package routes

import (
	"todoshow/config"
	"todoshow/handlers"
	"todoshow/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	r.Use(middleware.CORS(cfg))

	authH := &handlers.AuthHandler{DB: db, Cfg: cfg}
	projH := &handlers.ProjectHandler{DB: db}
	iterH := &handlers.IterationHandler{DB: db, P: projH}
	itemH := &handlers.WorkItemHandler{DB: db, P: projH}
	cmtH := &handlers.CommentHandler{DB: db, P: projH}

	api := r.Group("/api")
	{
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)

		auth := api.Group("")
		auth.Use(middleware.Auth(cfg))
		{
			auth.GET("/auth/me", authH.Me)
			auth.GET("/users", authH.ListUsers)

			auth.GET("/projects", projH.List)
			auth.POST("/projects", projH.Create)
			auth.GET("/projects/:id", projH.Get)
			auth.PUT("/projects/:id", projH.Update)
			auth.DELETE("/projects/:id", projH.Delete)
			auth.GET("/projects/:id/members", projH.Members)
			auth.POST("/projects/:id/members", projH.AddMember)
			auth.DELETE("/projects/:id/members/:userId", projH.RemoveMember)
			auth.GET("/projects/:id/dashboard", projH.Dashboard)

			auth.GET("/projects/:id/iterations", iterH.List)
			auth.POST("/projects/:id/iterations", iterH.Create)
			auth.PUT("/iterations/:id", iterH.Update)
			auth.DELETE("/iterations/:id", iterH.Delete)

			auth.GET("/projects/:id/workitems", itemH.List)
			auth.POST("/projects/:id/workitems", itemH.Create)
			auth.GET("/projects/:id/kanban", itemH.Kanban)
			auth.GET("/workitems/:id", itemH.Get)
			auth.PUT("/workitems/:id", itemH.Update)
			auth.PATCH("/workitems/:id/status", itemH.PatchStatus)
			auth.DELETE("/workitems/:id", itemH.Delete)

			auth.GET("/workitems/:id/comments", cmtH.List)
			auth.POST("/workitems/:id/comments", cmtH.Create)
		}
	}
}
