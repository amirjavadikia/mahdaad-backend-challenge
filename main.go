package main

import (
	"fmt"
	"sync"
)

type Event struct {
	Name string
	Data map[string]interface{}
}

var eventBus = make(chan Event)

func emailServiceSubscriber(wg *sync.WaitGroup) {
	defer wg.Done()
	for event := range eventBus {
		if event.Name == "CourseCreated" {
			courseName := event.Data["courseName"]
			fmt.Printf("[Email Service] 📧 Sending welcome email for course: %s\n", courseName)
		}
	}
}

func adminDashboardSubscriber(wg *sync.WaitGroup) {
	defer wg.Done()
	for event := range eventBus {
		if event.Name == "CourseCreated" {
			courseName := event.Data["courseName"]
			fmt.Printf("[Admin Service] 📈 Updating dashboard with new course: %s\n", courseName)
		}
	}
}

func searchIndexerSubscriber(wg *sync.WaitGroup) {
	defer wg.Done()
	for event := range eventBus {
		if event.Name == "CourseCreated" {
			courseID := event.Data["courseID"]
			fmt.Printf("[Search Service] 🔎 Indexing new course for search. ID: %v\n", courseID)
		}
	}
}

func createCourse(courseID int, courseName string) {
	fmt.Printf("\n--- Creating course '%s' ---\n", courseName)
	fmt.Println("[Course Service] ✅ Course saved to the database.")
	event := Event{
		Name: "CourseCreated",
		Data: map[string]interface{}{
			"courseID":   courseID,
			"courseName": courseName,
		},
	}
	fmt.Println("[Course Service] 📢 Publishing 'CourseCreated' event...")
	eventBus <- event
}

func main() {
	var wg sync.WaitGroup

	wg.Add(3)
	go emailServiceSubscriber(&wg)
	go adminDashboardSubscriber(&wg)
	go searchIndexerSubscriber(&wg)

	createCourse(101, "Advanced Go Programming")
	createCourse(202, "Introduction to Docker and Kubernetes")

	close(eventBus)

	fmt.Println("\n--- All events published. Waiting for subscribers to finish. ---")
	wg.Wait()
	fmt.Println("--- Program finished. ---")
}
