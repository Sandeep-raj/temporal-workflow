package activity

import (
	"context"
	"fmt"
	"math/rand"
	"taskscheduler/shared"
	"time"

	"go.temporal.io/sdk/activity"
)

type OrderActivities struct{}

type ShippingResult struct {
	TrackingNumber string `json:"tracking_number"`
	LabelURL       string `json:"label_url"`
	Carrier        string `json:"carrier"`
}

func NewOrderActivities() *OrderActivities {
	return &OrderActivities{}
}

func (a *OrderActivities) ValidateOrder(ctx context.Context, orderData shared.OrderData) (*shared.ValidationResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Validating order", "OrderID", orderData.OrderID)

	// Simulate validation logic
	if len(orderData.Items) == 0 {
		return &shared.ValidationResult{
			IsValid: false,
			Message: "Order must contain at least one item",
		}, nil
	}

	if orderData.TotalAmount <= 0 {
		return &shared.ValidationResult{
			IsValid: false,
			Message: "Invalid order amount",
		}, nil
	}

	// Simulate processing time
	time.Sleep(2 * time.Second)

	return &shared.ValidationResult{
		IsValid: true,
		Message: "Order validation successful",
	}, nil
}

func (a *OrderActivities) ProcessPayment(ctx context.Context, orderData shared.OrderData) (*shared.PaymentResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Processing payment", "OrderID", orderData.OrderID, "Amount", orderData.TotalAmount)

	// Simulate random payment failures (10% failure rate)
	if rand.Float32() < 0.1 {
		return &shared.PaymentResult{
			Success: false,
			Message: "Payment declined: Insufficient funds",
		}, nil
	}

	// Simulate processing time
	time.Sleep(3 * time.Second)

	return &shared.PaymentResult{
		Success:     true,
		Transaction: fmt.Sprintf("TXN-%d", time.Now().Unix()),
		Message:     "Payment processed successfully",
	}, nil
}

func (a *OrderActivities) ReserveInventory(ctx context.Context, orderData shared.OrderData) (*shared.InventoryResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Reserving inventory", "OrderID", orderData.OrderID)

	// Simulate inventory check
	for _, item := range orderData.Items {
		// Simulate occasional inventory conflicts (5% chance)
		if rand.Float32() < 0.05 {
			return &shared.InventoryResult{
				Reserved: false,
				Message:  fmt.Sprintf("Product %s is out of stock", item.ProductID),
			}, nil
		}
	}

	// Simulate processing time
	time.Sleep(2 * time.Second)

	return &shared.InventoryResult{
		Reserved: true,
		Message:  "Inventory reserved successfully",
	}, nil
}

func (a *OrderActivities) SendOrderConfirmation(ctx context.Context, orderData shared.OrderData) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Sending order confirmation email", "OrderID", orderData.OrderID, "Email", orderData.Email)

	// Simulate email sending with occasional failures
	if rand.Float32() < 0.1 {
		return fmt.Errorf("failed to send email: SMTP server unavailable")
	}

	time.Sleep(1 * time.Second)
	logger.Info("Order confirmation email sent successfully")
	return nil
}

func (a *OrderActivities) GenerateShippingLabel(ctx context.Context, orderData shared.OrderData) (*ShippingResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Generating shipping label", "OrderID", orderData.OrderID)

	// Simulate shipping label generation
	time.Sleep(2 * time.Second)

	return &ShippingResult{
		TrackingNumber: fmt.Sprintf("TRK-%d", time.Now().Unix()),
		LabelURL:       fmt.Sprintf("https://shipping.com/labels/%s.pdf", orderData.OrderID),
		Carrier:        "UPS",
	}, nil
}

func (a *OrderActivities) SendShippingConfirmation(ctx context.Context, orderData shared.OrderData, trackingNumber string) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Sending shipping confirmation", "OrderID", orderData.OrderID, "Tracking", trackingNumber)

	// Simulate email sending
	time.Sleep(1 * time.Second)
	logger.Info("Shipping confirmation sent successfully")
	return nil
}

func (a *OrderActivities) RefundPayment(ctx context.Context, orderData shared.OrderData) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Refunding payment", "OrderID", orderData.OrderID, "Amount", orderData.TotalAmount)

	// Simulate refund processing
	time.Sleep(2 * time.Second)
	logger.Info("Payment refunded successfully")
	return nil
}

func (a *OrderActivities) ReleaseInventory(ctx context.Context, orderData shared.OrderData) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Releasing reserved inventory", "OrderID", orderData.OrderID)

	// Simulate inventory release
	time.Sleep(1 * time.Second)
	logger.Info("Inventory released successfully")
	return nil
}
