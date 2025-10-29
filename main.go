package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	Name     string `json:"name`
	Password int    `json:"password"`
}

var Users = []User{
	{Name: "ranjith", Password: 10},
	{Name: "saleem", Password: 11},
}

var jwtKey = []byte("my_secret_key")

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Generate JWT
func GenerateJWT(username string) (string, error) {
	expirationTime := time.Now().Add(1 * time.Minute)
	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "GoServer",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

func Authmiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		tokenstr := c.GetHeader("Authorization")

		if tokenstr == "" {
			c.JSON(401, gin.H{"message": "token is missing"})
			c.Abort()
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenstr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("username", claims.Username)

		c.Next()

	}

}

func main() {

	router := gin.Default()

	router.POST("/login", LoginData)
	router.Use(Authmiddleware())

	router.Run("localhost:8888")

}

func LoginData(c *gin.Context) {

	var logindata User

	c.BindJSON(&logindata)

	// ctx := context.Background()
	// context.WithTimeout(ctx, time.Duration(10*time.Second))

	loginch := make(chan bool, 1)

	go func() {

		for _, Val := range Users {
			if logindata.Name == Val.Name && logindata.Password == Val.Password {
				loginch <- true
			}
		}
		close(loginch)
	}()

	select {
	case <-time.After(10 * time.Second):
		c.JSON(401, "No response from server !!!!\n")

	case value := <-loginch:
		if value == false {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user"})
			return

		}
		token, err := GenerateJWT(logindata.Name)
		if err != nil {
			fmt.Printf("error while generating token!!!!\n")
		}

		c.JSON(http.StatusOK, gin.H{"token": token})
	}

	fmt.Printf("data--------->%v\n", logindata)

}
