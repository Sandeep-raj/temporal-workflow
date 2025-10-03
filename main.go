package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"taskscheduler/shared"
	"taskscheduler/worker"

	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "worker" {
		// Start worker
		fmt.Println("Starting Temporal worker...")
		if err := worker.StartWorker(); err != nil {
			log.Fatal("Failed to start worker:", err)
		}
		return
	}

	// Start workflow
	startWorkflow()
}

func startWorkflow() {
	// Create Temporal client
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatal("Unable to create client", err)
	}
	defer c.Close()

	// Create order data
	orderData := shared.OrderData{
		OrderID:    uuid.New().String(),
		CustomerID: "cust-123",
		Email:      "customer@example.com",
		Items: []shared.Item{
			{ProductID: "prod-1", Quantity: 2, Price: 29.99},
			{ProductID: "prod-2", Quantity: 1, Price: 49.99},
		},
		TotalAmount: 109.97,
		PaymentInfo: shared.Payment{
			PaymentMethod: "credit_card",
			CardLastFour:  "4242",
			Amount:        109.97,
		},
		ShippingAddress: shared.Address{
			Street:  "123 Main St",
			City:    "New York",
			State:   "NY",
			ZipCode: "10001",
			Country: "USA",
		},
	}

	// Workflow options
	options := client.StartWorkflowOptions{
		ID:        "order_" + orderData.OrderID,
		TaskQueue: "order-processing-task-queue",
	}

	// Start workflow
	fmt.Printf("Starting order processing workflow for OrderID: %s\n", orderData.OrderID)
	we, err := c.ExecuteWorkflow(context.Background(), options, "ProcessOrder", orderData)
	if err != nil {
		log.Fatal("Unable to execute workflow", err)
	}

	// Wait for result with interrupt handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt)
	go func() {
		<-signalCh
		fmt.Println("\nReceived interrupt signal, cancelling workflow...")
		cancel()
	}()

	var result shared.OrderResult
	err = we.Get(ctx, &result)
	if err != nil {
		log.Fatal("Workflow execution failed", err)
	}

	// Print result
	fmt.Printf("\nWorkflow completed!\n")
	fmt.Printf("Order ID: %s\n", result.OrderID)
	fmt.Printf("Status: %s\n", result.Status)
	fmt.Printf("Message: %s\n", result.Message)
	if result.TrackingNumber != "" {
		fmt.Printf("Tracking Number: %s\n", result.TrackingNumber)
	}
}
