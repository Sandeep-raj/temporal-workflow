package worker

import (
	"taskscheduler/workflow"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func StartWorker() error {
	// Create Temporal client
	c, err := client.Dial(client.Options{})
	if err != nil {
		return err
	}
	defer c.Close()

	// Create worker
	w := worker.New(c, "order-processing-task-queue", worker.Options{})

	// Register workflows and activities
	orderWorkflow := workflow.NewOrderWorkflow()

	w.RegisterWorkflow(orderWorkflow.ProcessOrder)
	w.RegisterActivity(orderWorkflow.Activities.ValidateOrder)
	w.RegisterActivity(orderWorkflow.Activities.ProcessPayment)
	w.RegisterActivity(orderWorkflow.Activities.ReserveInventory)
	w.RegisterActivity(orderWorkflow.Activities.SendOrderConfirmation)
	w.RegisterActivity(orderWorkflow.Activities.GenerateShippingLabel)
	w.RegisterActivity(orderWorkflow.Activities.SendShippingConfirmation)
	w.RegisterActivity(orderWorkflow.Activities.RefundPayment)
	w.RegisterActivity(orderWorkflow.Activities.ReleaseInventory)

	// Start worker
	err = w.Run(worker.InterruptCh())
	if err != nil {
		return err
	}

	return nil
}
