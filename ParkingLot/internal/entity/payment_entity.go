package entity

type PaymentModeType string

var (
	UPI  PaymentModeType = "upi"
	CARD PaymentModeType = "card"
)

type PaymentGatewayType string

var (
	Razorpay PaymentGatewayType = "razorpay"
	PayU     PaymentGatewayType = "payu"
)

type Payment struct {
	ID      int
	Mode    PaymentModeType
	Gateway PaymentGatewayType
}
