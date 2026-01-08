package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var store = make(map[string]string)

func main() {
	fmt.Println("URL Shortener")

	router := gin.Default()

	router.GET("/:key", func(c *gin.Context) {
		key := c.Param("key")
		url := store[key]
		if url == "" {
			c.JSON(404, gin.H{
				"message": "url not found",
			})
			return
		}
		c.Redirect(http.StatusMovedPermanently, url)

	})

	router.POST("/shorten", func(c *gin.Context) {
		var request ShortenRequest
		err := c.ShouldBindJSON(&request)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		shortenURL, err := GenerateShortKey(10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		store[shortenURL] = request.URL
		c.JSON(http.StatusOK, gin.H{
			"shortenURL": "localhost:8080/" + shortenURL,
		})
	})

	err := router.Run()
	if err != nil {
		panic(err)
	}
}
