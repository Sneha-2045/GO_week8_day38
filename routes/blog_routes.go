package routes

import (
	"github.com/gin-gonic/gin"

	"blog-api/controllers"
)

func BlogRoutes(router *gin.Engine) {

	blogs := router.Group("/blogs")
	{
		blogs.POST("/", controllers.CreateBlog)

		blogs.GET("/", controllers.GetBlogs)

		blogs.GET("/:id", controllers.GetBlog)

		blogs.PUT("/:id", controllers.UpdateBlog)

		blogs.DELETE("/:id", controllers.DeleteBlog)
	}
}