package routes

import(
	"github.com/gin-gonic/gin"
)

var router *gin.Engine

func init() {
    router = gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

}

func SetupRouter() *gin.Engine {
    return router
}
