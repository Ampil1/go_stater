package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start  := time.Now()
		path   := c.Request.URL.Path
		method := c.Request.Method

		c.Next() // process request

		duration := time.Since(start)
		status   := c.Writer.Status()

		// color code by status
		statusColor := "\033[32m" // green
		if status >= 400 && status < 500 {
			statusColor = "\033[33m" // yellow
		} else if status >= 500 {
			statusColor = "\033[31m" // red
		}
		reset := "\033[0m"

		fmt.Printf(
			"%s[%d]%s %s %s %v\n",
			statusColor, status, reset,
			method, path, duration,
		)
	}
}
