package model

import (
	"gorm.io/gorm"
)

type Books struct {
	gorm.Model
	Title string   `valid:"stringlength(3|100), required~Title is requred"`
	Price float64  `valid:"range(50|5000), required~Price is requred"`
	Code  string   `valid:"stringlength(8|8), required~Code is requred"`
}