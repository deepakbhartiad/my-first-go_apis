package routes

import (
    "github.com/gin-gonic/gin"
    "github.com/deepak/go-ecom-api/controllers"
    "github.com/deepak/go-ecom-api/utils"
)

func AuthRoutes(r *gin.Engine) {
    r.POST("/register", controllers.Register)
    r.POST("/login", controllers.Login)
    protected := r.Group("/")
    protected.Use(utils.JWTMiddleware())
    protected.GET("/me", controllers.Me)
}
