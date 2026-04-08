package response

import "github.com/gin-gonic/gin"

func OK(c *gin.Context, data any) {
	c.JSON(200, gin.H{
		"code":    "OK",
		"message": "success",
		"data":    data,
	})
}

func BadRequest(c *gin.Context, code, message string) {
	c.JSON(400, gin.H{
		"code":    code,
		"message": message,
	})
}

func Unauthorized(c *gin.Context, code, message string) {
	c.JSON(401, gin.H{
		"code":    code,
		"message": message,
	})
}
