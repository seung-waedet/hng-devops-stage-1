package main
import (
    "net/http"
    "github.com/gin-gonic/gin"
)
func main() {
    r := gin.Default()
    r.GET("/", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "API is running",
        })
    })
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "healthy",
        })
    })
    r.GET("/me", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "name":   "Seung-wa Akpan",
            "email":  "victorakpan169@gmail.com",
            "github": "https://github.com/seung-waedet",
        })
    })
    r.Run(":3000")
}
