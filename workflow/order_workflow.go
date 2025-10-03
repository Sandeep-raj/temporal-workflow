package workflow

import (
	"fmt"
	"taskscheduler/activity"
	"taskscheduler/shared"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

type OrderWorkflow struct {
	Activities *activity.OrderActivities
}

func NewOrderWorkflow() *OrderWorkflow {
	return &OrderWorkflow{
		Activities: activity.NewOrderActivities(),
	}
}

func (w *OrderWorkflow) ProcessOrder(ctx workflow.Context, orderData shared.OrderData) (*shared.OrderResult, error) {
	logger := workflow.GetLogger(ctx)
	result := &shared.OrderResult{
		OrderID:     orderData.OrderID,
		ProcessedAt: workflow.Now(ctx),
	}

	// Set workflow options
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 2,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    time.Minute,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// Track completed steps for compensation
	var completedSteps []string

	// Step 1: Validate Order
	logger.Info("Starting order validation", "OrderID", orderData.OrderID)
	validationResult, err := w.ValidateOrder(ctx, orderData)
	if err != nil {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Order validation failed: %v", err)
		return result, err
	}

	// Check validation result
	if !validationResult.IsValid {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Order validation failed: %s", validationResult.Message)
		return result, fmt.Errorf("order validation failed: %s", validationResult.Message)
	}
	completedSteps = append(completedSteps, "validation")

	// Step 2: Process Payment
	logger.Info("Processing payment", "OrderID", orderData.OrderID)
	paymentResult, err := w.ProcessPayment(ctx, orderData)
	if err != nil {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Payment processing failed: %v", err)
		return result, err
	}

	// Check payment result
	if !paymentResult.Success {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Payment processing failed: %s", paymentResult.Message)
		return result, fmt.Errorf("payment processing failed: %s", paymentResult.Message)
	}
	completedSteps = append(completedSteps, "payment")

	// Step 3: Reserve Inventory
	logger.Info("Reserving inventory", "OrderID", orderData.OrderID)
	inventoryResult, err := w.ReserveInventory(ctx, orderData)
	if err != nil {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Inventory reservation failed: %v", err)

		// Compensation: Refund payment
		if err := w.CompensatePayment(ctx, orderData); err != nil {
			logger.Error("Failed to refund payment during compensation", "Error", err)
		}
		return result, err
	}

	// Check inventory result
	if !inventoryResult.Reserved {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Inventory reservation failed: %s", inventoryResult.Message)

		// Compensation: Refund payment
		if err := w.CompensatePayment(ctx, orderData); err != nil {
			logger.Error("Failed to refund payment during compensation", "Error", err)
		}
		return result, fmt.Errorf("inventory reservation failed: %s", inventoryResult.Message)
	}
	completedSteps = append(completedSteps, "inventory")

	// Step 4: Send Order Confirmation
	logger.Info("Sending order confirmation", "OrderID", orderData.OrderID)
	if err := w.SendOrderConfirmation(ctx, orderData); err != nil {
		logger.Warn("Failed to send order confirmation email", "Error", err)
		// Continue workflow even if email fails
	}

	// Step 5: Prepare Shipment (with human intervention for high-value orders)
	if orderData.TotalAmount > 1000 {
		logger.Info("High-value order, waiting for manual approval", "OrderID", orderData.OrderID)

		// Wait for manual approval with timeout
		approvalCtx, cancelHandler := workflow.WithCancel(ctx)
		selector := workflow.NewSelector(approvalCtx)

		var approvalSignal string
		selector.AddReceive(workflow.GetSignalChannel(approvalCtx, "approval"), func(c workflow.ReceiveChannel, more bool) {
			c.Receive(approvalCtx, &approvalSignal)
		})

		// Set timeout for approval
		timerFuture := workflow.NewTimer(approvalCtx, time.Hour*24)
		selector.AddFuture(timerFuture, func(f workflow.Future) {
			cancelHandler()
		})

		selector.Select(approvalCtx)

		if approvalSignal != "approved" {
			result.Status = "CANCELLED"
			result.Message = "Order cancelled - manual approval not received within 24 hours"

			// Compensation: Release inventory and refund payment
			w.ExecuteCompensation(ctx, orderData, completedSteps)
			return result, fmt.Errorf("manual approval not received")
		}
	}

	// Step 6: Generate Shipping Label
	logger.Info("Generating shipping label", "OrderID", orderData.OrderID)
	shippingResult, err := w.GenerateShippingLabel(ctx, orderData)
	if err != nil {
		result.Status = "FAILED"
		result.Message = fmt.Sprintf("Shipping label generation failed: %v", err)

		// Compensation: Release inventory and refund payment
		w.ExecuteCompensation(ctx, orderData, completedSteps)
		return result, err
	}
	completedSteps = append(completedSteps, "shipping")

	// Step 7: Send Shipping Confirmation
	logger.Info("Sending shipping confirmation", "OrderID", orderData.OrderID)
	if err := w.SendShippingConfirmation(ctx, orderData, shippingResult.TrackingNumber); err != nil {
		logger.Warn("Failed to send shipping confirmation email", "Error", err)
	}

	// Update order status
	result.Status = "COMPLETED"
	result.TrackingNumber = shippingResult.TrackingNumber
	result.ShippingLabel = shippingResult.LabelURL
	result.Message = "Order processed successfully"

	logger.Info("Order processing completed successfully", "OrderID", orderData.OrderID)
	return result, nil
}

func (w *OrderWorkflow) ValidateOrder(ctx workflow.Context, orderData shared.OrderData) (*shared.ValidationResult, error) {
	var result shared.ValidationResult
	err := workflow.ExecuteActivity(ctx, w.Activities.ValidateOrder, orderData).Get(ctx, &result)
	return &result, err
}

func (w *OrderWorkflow) ProcessPayment(ctx workflow.Context, orderData shared.OrderData) (*shared.PaymentResult, error) {
	var result shared.PaymentResult
	err := workflow.ExecuteActivity(ctx, w.Activities.ProcessPayment, orderData).Get(ctx, &result)
	return &result, err
}

func (w *OrderWorkflow) ReserveInventory(ctx workflow.Context, orderData shared.OrderData) (*shared.InventoryResult, error) {
	var result shared.InventoryResult
	err := workflow.ExecuteActivity(ctx, w.Activities.ReserveInventory, orderData).Get(ctx, &result)
	return &result, err
}

func (w *OrderWorkflow) SendOrderConfirmation(ctx workflow.Context, orderData shared.OrderData) error {
	return workflow.ExecuteActivity(ctx, w.Activities.SendOrderConfirmation, orderData).Get(ctx, nil)
}

func (w *OrderWorkflow) GenerateShippingLabel(ctx workflow.Context, orderData shared.OrderData) (*activity.ShippingResult, error) {
	var result activity.ShippingResult
	err := workflow.ExecuteActivity(ctx, w.Activities.GenerateShippingLabel, orderData).Get(ctx, &result)
	return &result, err
}

func (w *OrderWorkflow) SendShippingConfirmation(ctx workflow.Context, orderData shared.OrderData, trackingNumber string) error {
	return workflow.ExecuteActivity(ctx, w.Activities.SendShippingConfirmation, orderData, trackingNumber).Get(ctx, nil)
}

func (w *OrderWorkflow) CompensatePayment(ctx workflow.Context, orderData shared.OrderData) error {
	return workflow.ExecuteActivity(ctx, w.Activities.RefundPayment, orderData).Get(ctx, nil)
}

func (w *OrderWorkflow) ExecuteCompensation(ctx workflow.Context, orderData shared.OrderData, completedSteps []string) {
	logger := workflow.GetLogger(ctx)

	// Execute compensation in reverse order
	for i := len(completedSteps) - 1; i >= 0; i-- {
		step := completedSteps[i]
		switch step {
		case "shipping":
			// No compensation needed for shipping label generation
		case "inventory":
			if err := workflow.ExecuteActivity(ctx, w.Activities.ReleaseInventory, orderData).Get(ctx, nil); err != nil {
				logger.Error("Failed to release inventory during compensation", "Error", err)
			}
		case "payment":
			if err := workflow.ExecuteActivity(ctx, w.Activities.RefundPayment, orderData).Get(ctx, nil); err != nil {
				logger.Error("Failed to refund payment during compensation", "Error", err)
			}
		case "validation":
			// No compensation needed for validation
		}
	}
}
