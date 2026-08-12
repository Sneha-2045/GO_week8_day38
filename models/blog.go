package models

import "gorm.io/gorm"

type Blog struct {
	gorm.Model

	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Author  string `json:"author" binding:"required"`
}