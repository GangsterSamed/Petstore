package models

import "time"

type User struct {
	ID         int    `json:"id" example:"1"`
	Username   string `json:"username" example:"john_doe"`
	FirstName  string `json:"firstName" example:"John"`
	LastName   string `json:"lastName" example:"Doe"`
	Email      string `json:"email" example:"user@example.com"`
	Password   string `json:"password" example:"pa$$w0rd"`
	Phone      string `json:"phone" example:"+1234567890"`
	UserStatus int    `json:"userStatus" example:"1"`
}

type Pet struct {
	ID       int64    `json:"id" example:"1"`
	Category Category `json:"category"`
	Name     string   `json:"name" example:"doggie"`
	Tags     []Tag    `json:"tags"`
	Status   string   `json:"status" enums:"available,pending,sold" example:"available"`
}

type Tag struct {
	ID   int64  `json:"id" example:"1"`
	Name string `json:"name" example:"dogs"`
}

type Category struct {
	ID   int64  `json:"id" example:"1"`
	Name string `json:"name" example:"tag1"`
}

type Order struct {
	ID       int64     `json:"id" example:"1"`
	PetID    int64     `json:"petId" example:"1"`
	Quantity int       `json:"quantity" example:"2"`
	ShipDate time.Time `json:"shipDate" format:"date-time" example:"2025-04-12T02:19:59.530Z"`
	Status   string    `json:"status" enums:"placed,approved,delivered" example:"placed"`
	Complete bool      `json:"complete" example:"true"`
}

type ApiResponse struct {
	Code    int    `json:"code"`
	Type    string `json:"type"`
	Message string `json:"message"`
}
