package routes

import (
    "github.com/gin-gonic/gin"
    "my-crud-app/backend/controllers"
    "my-crud-app/backend/middleware"
)

func RegisterRoutes(r *gin.Engine) {
    r.POST("/login", controllers.Login)

    auth := r.Group("/")
    auth.Use(middleware.AuthMiddleware())
    {
        auth.GET("/users", controllers.GetUsers)
        auth.POST("/users", middleware.AdminOnly(), controllers.CreateUser)
        auth.PUT("/users/:id", middleware.AdminOnly(), controllers.UpdateUser)
        auth.DELETE("/users/:id", middleware.AdminOnly(), controllers.DeleteUser)
    }
}