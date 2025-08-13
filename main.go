package main

import (
    "github.com/gin-gonic/gin"
    "github.com/deepak/go-ecom-api/routes"
)

func main() {
    r := gin.Default()
    routes.AuthRoutes(r)
    r.Run(":8080")
}
