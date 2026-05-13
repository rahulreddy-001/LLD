package entity

import "time"

type Passenger struct {
	ID            int
	Email         string
	Name          string
	Password      string
	Salt          string
	IsVerified    bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
}

type Driver struct {
	ID            int
	Email         string
	Name          string
	Password      string
	Salt          string
	IsVerified    bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
}

type Vechile struct {
	ID             int
	Type           string
	RegistrationID string
	InsuranceID    *string
	OwnedBy        int
}

type DriverVehicleAssignment struct {
	ID           int
	DriverID     int
	VehicleID    int
	AssignedAt   time.Time
	UnassignedAt time.Time
}

type Location struct {
	ID     int
	LatID  float32
	LongID float32
	Name   string
}

type Ride struct {
	ID                    int
	LocationFrom          Location
	LocationTo            Location
	Status                string //"waiting_for_driver_assignment,ride_cancelled_by_passenger,ride_cancelled_by_system,ride_cancelled_by_driver"
	Fare                  Fare
	PassengerID           int
	DriverID              int
	Payment               Payment
	EstimatedTimeToDrop   *time.Time
	EstimatedTimeToPickUp *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
	CancelledAt           *time.Time
}

type Fare struct {
	BasePrice                    int
	GST_P                        float32
	GST                          int
	WaitingCharges_P             float32
	WaitingCharges               int
	AdditionalCharges            int
	AdditionalChargesDescription string

	Discount_P float32
	Discount   int

	Total int
}

type Payment struct {
	ID             int
	Price          float32
	Mode           string  // "cash,online"
	PaymentGateway *string // "razorpay,justpay,payu"
	Status         string  // "success,failed,refunded"
	SuccessTxnId   *string
	RefundedTxnId  *string

	CreatedAt time.Time
	UpdatedAt time.Time
}
