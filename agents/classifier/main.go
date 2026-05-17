package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/user/lab13_var2/pkg/classifier"
)

func main() {
	agentID := os.Getenv("AGENT_ID")
	if agentID == "" {
		agentID = "classifier-1"
	}
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("[%s] Failed to connect to NATS: %v", agentID, err)
	}
	defer nc.Close()

	log.Printf("[%s] Agent started, connected to NATS at %s", agentID, natsURL)

	taskCounter := 0

	nc.QueueSubscribe("tasks.classify", "classifiers", func(m *nats.Msg) {
		taskCounter++
		startTime := time.Now()

		var ticket classifier.Ticket
		if err := json.Unmarshal(m.Data, &ticket); err != nil {
			log.Printf("[%s] ERROR: Failed to unmarshal ticket: %v", agentID, err)
			return
		}

		log.Printf("[%s] INFO: Processing ticket %s (subject: %s)", agentID, ticket.ID, ticket.Subject)

		result := classifier.Classify(ticket)

		log.Printf("[%s] INFO: Ticket %s classified as %s/%s (department: %s)",
			agentID, ticket.ID, result.Category, result.Priority, result.AssignedDepartment)

		response, _ := json.Marshal(result)
		nc.Publish("tasks.classified", response)

		elapsed := time.Since(startTime)
		log.Printf("[%s] INFO: Completed ticket %s in %v (total processed: %d)",
			agentID, ticket.ID, elapsed, taskCounter)
	})

	select {}
}
