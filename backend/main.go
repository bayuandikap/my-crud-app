package main

import (
    "github.com/gin-gonic/gin"
    "my-crud-app/backend/database"
    "my-crud-app/backend/models"
    "my-crud-app/backend/routes"
)

func main() {
    database.Connect()
    database.DB.AutoMigrate(&models.User{})

    r := gin.Default()
    routes.RegisterRoutes(r)
    r.Run(":8080")
}