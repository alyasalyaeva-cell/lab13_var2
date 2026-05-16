package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/user/lab13_var2/pkg/kbsearch"
)

func main() {
	agentID := os.Getenv("AGENT_ID")
	if agentID == "" {
		agentID = "kb_search-1"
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

	log.Printf("[%s] KB Search Agent started, connected to NATS at %s", agentID, natsURL)

	taskCounter := 0

	nc.Subscribe("tasks.kb_search", func(m *nats.Msg) {
		taskCounter++
		startTime := time.Now()

		var classification kbsearch.Classification
		if err := json.Unmarshal(m.Data, &classification); err != nil {
			log.Printf("[%s] ERROR: Failed to unmarshal: %v", agentID, err)
			return
		}

		log.Printf("[%s] INFO: Searching KB for ticket %s (category: %s)",
			agentID, classification.TicketID, classification.Category)

		result := kbsearch.Search(classification)

		if result.Found {
			log.Printf("[%s] INFO: Found %d articles for ticket %s",
				agentID, len(result.Articles), classification.TicketID)
		} else {
			log.Printf("[%s] WARNING: No articles found for ticket %s", agentID, classification.TicketID)
		}

		response, _ := json.Marshal(result)
		nc.Publish("tasks.kb_found", response)

		elapsed := time.Since(startTime)
		log.Printf("[%s] INFO: Completed KB search for %s in %v (total: %d)",
			agentID, classification.TicketID, elapsed, taskCounter)
	})

	select {}
}
