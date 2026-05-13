package entity

import "time"

type User struct {
	ID            int
	Name          string
	Email         string
	Password      string
	Salt          string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
}

type Order struct {
	ID          int
	UserID      int
	ResturantID int
	Items       []OrderItem `gorm:"type:jsonb"`
	Bill        Bill

	CreatedAt time.Time
}

type Bill struct {
	DiscountP int64
	Discount  int64

	GSTP int64
	GST  int64

	Total int64
}

type OrderItem struct {
	FoodItemID int

	Name        string
	Description string
	Price       int64
	Quantity    int

	Total int64
}

type FoodItem struct {
	ID          int
	ResturantID int
	Name        string
	Description string
	Price       int64

	Status int // {1:'available', 2:'outofstock', 3:'archived'}
}

type Resturant struct {
	ID      int
	Name    string
	Address string

	DiscountP int64
}
