package main

import "gorm.io/gorm"

type Recipe struct {
	gorm.Model
	Title       string
	Ingredients string
	Instruction string
	PrepTime    int

	UserID uint `gorm:"index"`
}
