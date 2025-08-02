package main

import (
	"errors"
	"fmt"
)

func createOrder(orderID string) error {
	fmt.Printf("  [Order Service] Creating order %s... ✅\n", orderID)
	return nil
}

func cancelOrder(orderID string) error {
	fmt.Printf("  [Order Service] Compensating: Cancelling order %s... ⏪\n", orderID)
	return nil
}

func deductInventory(orderID string, fail bool) error {
	fmt.Printf("  [Inventory Service] Deducting inventory for order %s... ", orderID)
	if fail {
		fmt.Println("failed. ❌")
		return errors.New("not enough inventory")
	}
	fmt.Println("✅")
	return nil
}

func restoreInventory(orderID string) error {
	fmt.Printf("  [Inventory Service] Compensating: Restoring inventory for order %s... ⏪\n", orderID)
	return nil
}

func processPayment(orderID string, fail bool) error {
	fmt.Printf("  [Payment Service] Processing payment for order %s... ", orderID)
	if fail {
		fmt.Println("failed. ❌")
		return errors.New("payment declined by gateway")
	}
	fmt.Println("✅")
	return nil
}

func ExecuteOrderSaga(orderID string, failInventory bool, failPayment bool) error {
	fmt.Printf("Starting Saga for Order ID: %s\n", orderID)

	if err := createOrder(orderID); err != nil {
		fmt.Println("Saga failed at Step 1: Create Order. No compensation needed.")
		return err
	}

	if err := deductInventory(orderID, failInventory); err != nil {
		fmt.Println("Saga failed at Step 2: Deduct Inventory. Starting compensation...")
		cancelOrder(orderID)
		return err
	}

	if err := processPayment(orderID, failPayment); err != nil {
		fmt.Println("Saga failed at Step 3: Process Payment. Starting compensation...")
		restoreInventory(orderID)
		cancelOrder(orderID)
		return err
	}

	fmt.Printf("Saga for Order ID: %s completed successfully! 🎉\n", orderID)
	return nil
}

func main() {
	fmt.Println("--- Scenario 1: Successful Saga ---")
	ExecuteOrderSaga("ORDER-101", false, false)

	fmt.Println("\n--- Scenario 2: Inventory Deduction Fails ---")
	ExecuteOrderSaga("ORDER-102", true, false)

	fmt.Println("\n--- Scenario 3: Payment Processing Fails ---")
	ExecuteOrderSaga("ORDER-103", false, true)
}
