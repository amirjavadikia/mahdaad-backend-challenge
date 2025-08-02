package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type UpdateMessage struct {
	UserID   int
	NewEmail string
	Attempts int
}

var (
	updateQueue       []UpdateMessage
	deadLetterQueue   []UpdateMessage
	queueMutex        = &sync.Mutex{}
	maxRetries        = 3
	serviceShouldFail = true
)

func updateUserInShippingService(msg UpdateMessage) error {
	fmt.Printf("  [Worker] Attempting to sync data for UserID %d (Attempt %d)...\n", msg.UserID, msg.Attempts)
	if serviceShouldFail {
		fmt.Println("    -> Shipping Service is down. ❌")
		return errors.New("shipping service unavailable")
	}

	fmt.Printf("    -> Synced UserID %d with new email %s. ✅\n", msg.UserID, msg.NewEmail)
	return nil
}

func publishUserUpdate(userID int, newEmail string) {
	queueMutex.Lock()
	defer queueMutex.Unlock()

	msg := UpdateMessage{UserID: userID, NewEmail: newEmail, Attempts: 0}
	updateQueue = append(updateQueue, msg)
	fmt.Printf("[Publisher] 📢 Queued update for UserID %d.\n", userID)
}

func worker() {
	fmt.Println("[Worker] 👷 Worker started. Listening for messages...")
	for {
		queueMutex.Lock()
		if len(updateQueue) == 0 {
			queueMutex.Unlock()
			time.Sleep(1 * time.Second)
			continue
		}

		message := updateQueue[0]
		updateQueue = updateQueue[1:]
		queueMutex.Unlock()

		message.Attempts++
		err := updateUserInShippingService(message)

		if err != nil {
			if message.Attempts >= maxRetries {
				queueMutex.Lock()
				deadLetterQueue = append(deadLetterQueue, message)
				queueMutex.Unlock()
				fmt.Printf("  [Worker] 💀 Message for UserID %d failed after %d attempts. Moved to DLQ.\n", message.UserID, message.Attempts)
			} else {
				queueMutex.Lock()
				updateQueue = append(updateQueue, message)
				queueMutex.Unlock()
				fmt.Printf("  [Worker] Re-queuing message for UserID %d for a later attempt.\n", message.UserID)
			}
		}
	}
}

func main() {
	go worker()

	publishUserUpdate(101, "new.email.101@example.com")
	publishUserUpdate(202, "another.new.email.202@example.com")

	fmt.Println("\n--- Phase 1: Destination service is DOWN. Worker is retrying... ---")
	time.Sleep(5 * time.Second)

	fmt.Println("\n--- Phase 2: Destination service is now ONLINE. ---")
	serviceShouldFail = false
	time.Sleep(5 * time.Second)

	queueMutex.Lock()
	fmt.Println("\n--- Final Queue States ---")
	fmt.Printf("Messages remaining in main queue: %d\n", len(updateQueue))
	fmt.Printf("Messages in Dead-Letter Queue (DLQ): %d\n", len(deadLetterQueue))
	if len(deadLetterQueue) > 0 {
		fmt.Printf("  DLQ Content: %+v\n", deadLetterQueue)
	}
	queueMutex.Unlock()
}
