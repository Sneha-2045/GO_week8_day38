package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"blog-api/config"
	"blog-api/models"
)

// Create Blog
func CreateBlog(c *gin.Context) {

	var blog models.Blog

	if err := c.ShouldBindJSON(&blog); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	result := config.DB.Create(&blog)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Blog created successfully",
		"blog":    blog,
	})
}

// Get All Blogs
func GetBlogs(c *gin.Context) {

	var blogs []models.Blog

	result := config.DB.Find(&blogs)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(blogs),
		"blogs": blogs,
	})
}

// Get Single Blog
func GetBlog(c *gin.Context) {

	id := c.Param("id")

	var blog models.Blog

	result := config.DB.First(&blog, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Blog not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"blog": blog,
	})
}

// Update Blog
func UpdateBlog(c *gin.Context) {

	id := c.Param("id")

	var blog models.Blog

	result := config.DB.First(&blog, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Blog not found",
		})
		return
	}

	var input struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Author  string `json:"author"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if input.Title != "" {
		blog.Title = input.Title
	}

	if input.Content != "" {
		blog.Content = input.Content
	}

	if input.Author != "" {
		blog.Author = input.Author
	}

	config.DB.Save(&blog)

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog updated successfully",
		"blog":    blog,
	})
}

// Delete Blog
func DeleteBlog(c *gin.Context) {

	idString := c.Param("id")

	id, err := strconv.ParseUint(idString, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid blog ID",
		})
		return
	}

	var blog models.Blog

	result := config.DB.First(&blog, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Blog not found",
		})
		return
	}

	config.DB.Delete(&blog)

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog deleted successfully",
	})
}