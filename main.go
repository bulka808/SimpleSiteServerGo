package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := GetConfig()
	r := gin.Default()

	r.LoadHTMLGlob("templates/**/*.html")
	r.Static("/static", "./static")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "main", gin.H{
			"Title": "Hello World",
		})
	})

	r.Run(cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port))
}
