package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/user/lab13_var2/pkg/escalation"
)

func main() {
	agentID := os.Getenv("AGENT_ID")
	if agentID == "" {
		agentID = "escalation-1"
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

	log.Printf("[%s] Escalation Agent started, connected to NATS at %s", agentID, natsURL)

	taskCounter := 0

	nc.Subscribe("tasks.escalate", func(m *nats.Msg) {
		taskCounter++
		startTime := time.Now()

		var payload struct {
			Response       escalation.Response       `json:"response"`
			Classification escalation.Classification `json:"classification"`
		}
		if err := json.Unmarshal(m.Data, &payload); err != nil {
			log.Printf("[%s] ERROR: Failed to unmarshal: %v", agentID, err)
			return
		}

		log.Printf("[%s] INFO: Checking escalation for ticket %s (confidence: %.2f, priority: %s)",
			agentID, payload.Response.TicketID, payload.Response.Confidence, payload.Classification.Priority)

		result := escalation.Handle(payload.Response, payload.Classification)

		log.Printf("[%s] INFO: Ticket %s -> status=%s, level=%d, to=%s, reason=%s",
			agentID, result.TicketID, result.Status, result.EscalationLevel, result.EscalatedTo, result.Reason)

		responseData, _ := json.Marshal(result)
		nc.Publish("tasks.escalated", responseData)

		elapsed := time.Since(startTime)
		log.Printf("[%s] INFO: Completed escalation check for %s in %v (total: %d)",
			agentID, payload.Response.TicketID, elapsed, taskCounter)
	})

	select {}
}
