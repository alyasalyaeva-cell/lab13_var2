package escalation

type Response struct {
	TicketID       string  `json:"ticket_id"`
	Response       string  `json:"response"`
	Confidence     float64 `json:"confidence"`
	RequiresReview bool    `json:"requires_review"`
}

type Classification struct {
	TicketID           string `json:"ticket_id"`
	Category           string `json:"category"`
	Priority           string `json:"priority"`
	AssignedDepartment string `json:"assigned_department"`
}

type EscalationResult struct {
	TicketID        string `json:"ticket_id"`
	EscalatedTo     string `json:"escalated_to"`
	EscalationLevel int    `json:"escalation_level"`
	Status          string `json:"status"`
	Reason          string `json:"reason"`
}

var escalationHistory = make(map[string]int)

func Handle(response Response, classification Classification) EscalationResult {
	ticketID := response.TicketID
	escalationHistory[ticketID]++
	level := escalationHistory[ticketID]
	reason := ""

	if !response.RequiresReview && classification.Priority != "critical" {
		return EscalationResult{
			TicketID:        ticketID,
			EscalatedTo:     "none",
			EscalationLevel: 0,
			Status:          "resolved_automatically",
			Reason:          "no_escalation_needed",
		}
	}

	if level > 3 {
		return EscalationResult{
			TicketID:        ticketID,
			EscalatedTo:     "manager",
			EscalationLevel: level,
			Status:          "escalated_max",
			Reason:          "max_escalation_exceeded",
		}
	}

	switch {
	case classification.Priority == "critical":
		reason = "critical_priority"
	case response.Confidence < 0.3:
		reason = "no_articles_found"
	case response.Confidence < 0.7:
		reason = "low_confidence"
	default:
		reason = "requires_review"
	}

	var escalatedTo string
	switch level {
	case 1:
		escalatedTo = "junior_engineer"
	case 2:
		escalatedTo = "senior_engineer"
	case 3:
		escalatedTo = "team_lead"
	default:
		escalatedTo = "manager"
	}

	return EscalationResult{
		TicketID:        ticketID,
		EscalatedTo:     escalatedTo,
		EscalationLevel: level,
		Status:          "escalated",
		Reason:          reason,
	}
}
