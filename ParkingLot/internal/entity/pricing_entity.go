package entity

type VechileType string

var (
	TRUCK    VechileType = "Truck"
	CAR_MINI VechileType = "CarMini"
	CAR      VechileType = "Car"
	CAR_BIG  VechileType = "CarBig"
	BIKE     VechileType = "Bike"
	AUTO     VechileType = "Auto"
)

type Pricing struct {
	ID          int
	Hourly      float64
	Day         float64
	VechileType VechileType
}
