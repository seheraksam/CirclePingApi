package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
	"google.golang.org/api/option"
)

func main() {
	opt := option.WithCredentialsFile("serviceAccountKey.json")
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("Firebase başlatılamadı: %v\n", err)
	}

	authClient, err := app.Auth(context.Background())
	if err != nil {
		log.Fatalf("Auth client alınamadı: %v\n", err)
	}

	router := gin.Default()

	router.GET("/protected", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" || !strings.HasPrefix(token, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token yok veya geçersiz format"})
			return
		}

		idToken := strings.TrimPrefix(token, "Bearer ")
		verifiedToken, err := authClient.VerifyIDToken(context.Background(), idToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token geçersiz"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Success",
			"uid":     verifiedToken.UID,
		})
	})

	log.Fatal(router.Run(":8080"))
}
