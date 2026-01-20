package controllers

import (
    "net/http"
    "my-crud-app/backend/database"
    "my-crud-app/backend/middleware"
    "my-crud-app/backend/models"
    "github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
    var creds struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&creds); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }

    var user models.User
    if err := database.DB.Where("email = ? AND password = ?", creds.Email, creds.Password).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    token, _ := middleware.GenerateJWT(user.Email, user.Role)
    c.JSON(http.StatusOK, gin.H{"token": token})
}