package models

import "time"

type User struct {
	ID  int32     `json:"id"`
	Name string   `json:"name" validate:"required"`
	DOB time.Time `json:"dob" validate:"required"`
	Age int       `json:"age"`
}

type CreateUserRequest struct {
	Name string `json:"name" validate:"required"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UpdateUserRequest struct {
	Name string `json:"name" validate:"required"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

type ListUsersResponse struct {
	Users []UserResponse `json:"users"`
}
