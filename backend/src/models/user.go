package models

type User struct {
	UserId    int    `json:"userId" form:"userId" binding:"required"`
	UserEmail string `json:"userEmail" form:"userEmail" binding:"required"`
}
