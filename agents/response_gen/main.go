package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/user/lab13_var2/pkg/responsegen"
)

func main() {
	agentID := os.Getenv("AGENT_ID")
	if agentID == "" {
		agentID = "response_gen-1"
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

	log.Printf("[%s] Response Generator Agent started, connected to NATS at %s", agentID, natsURL)

	taskCounter := 0

	nc.Subscribe("tasks.response_gen", func(m *nats.Msg) {
		taskCounter++
		startTime := time.Now()

		var result responsegen.KBResult
		if err := json.Unmarshal(m.Data, &result); err != nil {
			log.Printf("[%s] ERROR: Failed to unmarshal: %v", agentID, err)
			return
		}

		log.Printf("[%s] INFO: Generating response for ticket %s", agentID, result.TicketID)

		response := responsegen.Generate(result)

		log.Printf("[%s] INFO: Response for %s (confidence: %.2f, review: %v)",
			agentID, result.TicketID, response.Confidence, response.RequiresReview)

		responseData, _ := json.Marshal(response)
		nc.Publish("tasks.response_generated", responseData)

		elapsed := time.Since(startTime)
		log.Printf("[%s] INFO: Completed response for %s in %v (total: %d)",
			agentID, result.TicketID, elapsed, taskCounter)
	})

	select {}
}
