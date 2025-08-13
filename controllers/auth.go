package controllers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "time"
    "golang.org/x/crypto/bcrypt"
    "github.com/deepak/go-ecom-api/models"
)

var users = []models.User{} // In-memory fake DB

func Register(c *gin.Context) {
    var input models.User
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 14)
    input.Password = string(hashedPassword)
    input.ID = time.Now().Format("20060102150405")
    users = append(users, input)

    c.JSON(http.StatusCreated, gin.H{"user": input})
}

func Login(c *gin.Context) {
    var input models.User
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    for _, u := range users {
        if u.Email == input.Email && bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(input.Password)) == nil {
            token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
                "user_id": u.ID,
                "exp":     time.Now().Add(time.Hour * 72).Unix(),
            })
            tokenString, _ := token.SignedString([]byte("supersecretkey"))
            c.JSON(http.StatusOK, gin.H{"token": tokenString, "user": u})
            return
        }
    }

    c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
}

func Me(c *gin.Context) {
    userID, _ := c.Get("user_id")
    for _, u := range users {
        if u.ID == userID {
            c.JSON(http.StatusOK, gin.H{"user": u})
            return
        }
    }
    c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}
