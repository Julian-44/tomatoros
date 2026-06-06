package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"strconv"
	"log"
)

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

func AuthRequired(accessSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        log.Printf("[AUTH] Header: %s", authHeader)
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
            c.Abort()
            return
        }
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
            c.Abort()
            return
        }
        tokenString := parts[1]
        log.Printf("[AUTH] Token: %s", tokenString)
        log.Printf("[AUTH] Using secret: %s", accessSecret)

        token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
            return []byte(accessSecret), nil
        })
        if err != nil {
            log.Printf("[AUTH] JWT validation error: %v", err)
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        claims, ok := token.Claims.(*Claims)
        if !ok || !token.Valid {
            log.Printf("[AUTH] Invalid claims or token not valid")
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
            c.Abort()
            return
        }
        log.Printf("[AUTH] Authorized userID: %d", claims.UserID)
        c.Set("userID", claims.UserID)
        c.Request.Header.Set("X-User-ID", strconv.FormatInt(claims.UserID, 10))
        c.Next()
    }
}
