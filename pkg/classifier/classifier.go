package classifier

import "strings"

type Ticket struct {
	ID          string `json:"id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Customer    string `json:"customer"`
}

type Classification struct {
	TicketID           string   `json:"ticket_id"`
	Category           string   `json:"category"`
	Priority           string   `json:"priority"`
	AssignedDepartment string   `json:"assigned_department"`
	Keywords           []string `json:"keywords"`
}

func Classify(ticket Ticket) Classification {
	subject := strings.ToLower(ticket.Subject)
	description := strings.ToLower(ticket.Description)
	combined := subject + " " + description

	category := "unclassified"
	priority := "low"
	department := "general"
	keywords := ExtractKeywords(combined)

	if strings.Contains(combined, "сеть") || strings.Contains(combined, "интернет") || strings.Contains(combined, "network") {
		category = "network"
		department = "network_team"
		priority = "medium"
	}
	if strings.Contains(combined, "программ") || strings.Contains(combined, "софт") || strings.Contains(combined, "software") || strings.Contains(combined, "windows") {
		category = "software"
		department = "software_team"
		priority = "medium"
	}
	if strings.Contains(combined, "желез") || strings.Contains(combined, "компьютер") || strings.Contains(combined, "hardware") || strings.Contains(combined, "монитор") {
		category = "hardware"
		department = "hardware_team"
		priority = "medium"
	}
	if strings.Contains(combined, "платёж") || strings.Contains(combined, "счёт") || strings.Contains(combined, "billing") || strings.Contains(combined, "оплат") {
		category = "billing"
		department = "billing_team"
		priority = "medium"
	}
	if strings.Contains(combined, "пароль") || strings.Contains(combined, "доступ") || strings.Contains(combined, "логин") || strings.Contains(combined, "password") || strings.Contains(combined, "login") {
		category = "access"
		department = "access_team"
		priority = "high"
	}

	if strings.Contains(combined, "сбой") || strings.Contains(combined, "ошибка") || strings.Contains(combined, "не работ") || strings.Contains(combined, "error") || strings.Contains(combined, "crash") {
		priority = "high"
	}
	if strings.Contains(combined, "критич") || strings.Contains(combined, "авария") || strings.Contains(combined, "critical") || strings.Contains(combined, "emergency") {
		priority = "critical"
		department = "incident_response"
	}

	if ticket.Description == "" {
		category = "unclassified"
		priority = "low"
	}

	return Classification{
		TicketID:           ticket.ID,
		Category:           category,
		Priority:           priority,
		AssignedDepartment: department,
		Keywords:           keywords,
	}
}

func ExtractKeywords(text string) []string {
	words := strings.Fields(text)
	stopWords := map[string]bool{"the": true, "a": true, "an": true, "is": true, "are": true, "в": true, "на": true, "с": true, "по": true, "для": true, "и": true, "не": true, "или": true}
	var keywords []string
	for _, w := range words {
		w = strings.Trim(w, ".,!?:;\"'()")
		if len(w) > 2 && !stopWords[w] {
			keywords = append(keywords, w)
		}
	}
	return keywords
}
