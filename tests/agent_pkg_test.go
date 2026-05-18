package tests

import (
	"testing"

	"github.com/user/lab13_var2/pkg/classifier"
	"github.com/user/lab13_var2/pkg/escalation"
	"github.com/user/lab13_var2/pkg/kbsearch"
	"github.com/user/lab13_var2/pkg/responsegen"
)

func TestClassifyNetworkTicket(t *testing.T) {
	ticket := classifier.Ticket{
		ID:          "TKT-001",
		Subject:     "Не работает интернет",
		Description: "Сбой сетевого подключения",
		Customer:    "user@test.com",
	}
	result := classifier.Classify(ticket)
	if result.Category != "network" {
		t.Errorf("Expected category 'network', got '%s'", result.Category)
	}
	if result.Priority != "high" {
		t.Errorf("Expected priority 'high', got '%s'", result.Priority)
	}
}

func TestClassifyAccessTicket(t *testing.T) {
	ticket := classifier.Ticket{
		ID:          "TKT-002",
		Subject:     "Сброс пароля",
		Description: "Забыл логин от почты",
		Customer:    "user@test.com",
	}
	result := classifier.Classify(ticket)
	if result.Category != "access" {
		t.Errorf("Expected category 'access', got '%s'", result.Category)
	}
	if result.Priority != "high" {
		t.Errorf("Expected priority 'high', got '%s'", result.Priority)
	}
}

func TestClassifyEmptyDescription(t *testing.T) {
	ticket := classifier.Ticket{
		ID:          "TKT-003",
		Subject:     "Проблема",
		Description: "",
		Customer:    "user@test.com",
	}
	result := classifier.Classify(ticket)
	if result.Category != "unclassified" {
		t.Errorf("Expected category 'unclassified', got '%s'", result.Category)
	}
	if result.Priority != "low" {
		t.Errorf("Expected priority 'low', got '%s'", result.Priority)
	}
}

func TestClassifyCriticalPriority(t *testing.T) {
	ticket := classifier.Ticket{
		ID:          "TKT-004",
		Subject:     "Критическая проблема",
		Description: "Авария в системе, срочно!",
		Customer:    "user@test.com",
	}
	result := classifier.Classify(ticket)
	if result.Priority != "critical" {
		t.Errorf("Expected priority 'critical', got '%s'", result.Priority)
	}
}

func TestClassifyBillingTicket(t *testing.T) {
	ticket := classifier.Ticket{
		ID:          "TKT-005",
		Subject:     "Оплата счета",
		Description: "Не проходит оплата",
		Customer:    "user@test.com",
	}
	result := classifier.Classify(ticket)
	if result.Category != "billing" {
		t.Errorf("Expected category 'billing', got '%s'", result.Category)
	}
}

func TestKBFoundArticles(t *testing.T) {
	classification := kbsearch.Classification{
		TicketID: "TKT-001",
		Category: "network",
		Keywords: []string{"интернет", "сеть"},
	}
	result := kbsearch.Search(classification)
	if !result.Found {
		t.Error("Expected articles to be found for network category")
	}
	for _, article := range result.Articles {
		if article.Category != "network" {
			t.Errorf("Expected article category 'network', got '%s'", article.Category)
		}
	}
}

func TestKBNoArticles(t *testing.T) {
	classification := kbsearch.Classification{
		TicketID: "TKT-099",
		Category: "unknown_category",
	}
	result := kbsearch.Search(classification)
	if result.Found {
		t.Error("Expected no articles for unknown category")
	}
}

func TestResponseGeneration(t *testing.T) {
	result := responsegen.KBResult{
		TicketID: "TKT-001",
		Found:    true,
		Articles: []responsegen.Article{
			{ID: "KB-001", Title: "Test", Summary: "Test summary", Category: "network", Relevance: 0.9},
		},
	}
	response := responsegen.Generate(result)
	if response.TicketID != "TKT-001" {
		t.Errorf("Expected ticket_id 'TKT-001', got '%s'", response.TicketID)
	}
	if response.Confidence != 0.9 {
		t.Errorf("Expected confidence 0.9, got %f", response.Confidence)
	}
}

func TestResponseNoArticles(t *testing.T) {
	result := responsegen.KBResult{
		TicketID: "TKT-002",
		Found:    false,
	}
	response := responsegen.Generate(result)
	if !response.RequiresReview {
		t.Error("Expected requires_review=true for no articles")
	}
}

func TestEscalationRequired(t *testing.T) {
	resp := escalation.Response{
		TicketID:       "TKT-001",
		Response:       "test",
		Confidence:     0.3,
		RequiresReview: true,
	}
	class := escalation.Classification{
		TicketID: "TKT-001",
		Priority: "high",
	}
	result := escalation.Handle(resp, class)
	if result.Status != "escalated" {
		t.Errorf("Expected status 'escalated', got '%s'", result.Status)
	}
	if result.EscalatedTo != "junior_engineer" {
		t.Errorf("Expected 'junior_engineer', got '%s'", result.EscalatedTo)
	}
}

func TestEscalationNotNeeded(t *testing.T) {
	resp := escalation.Response{
		TicketID:       "TKT-002",
		Response:       "test",
		Confidence:     0.95,
		RequiresReview: false,
	}
	class := escalation.Classification{
		TicketID: "TKT-002",
		Priority: "low",
	}
	result := escalation.Handle(resp, class)
	if result.Status != "resolved_automatically" {
		t.Errorf("Expected 'resolved_automatically', got '%s'", result.Status)
	}
}
