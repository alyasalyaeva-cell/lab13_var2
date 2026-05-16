package kbsearch

import (
	"math/rand"
	"strings"
	"time"
)

type Classification struct {
	TicketID           string   `json:"ticket_id"`
	Category           string   `json:"category"`
	Priority           string   `json:"priority"`
	AssignedDepartment string   `json:"assigned_department"`
	Keywords           []string `json:"keywords"`
}

type Article struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Summary   string  `json:"summary"`
	Category  string  `json:"category"`
	Relevance float64 `json:"relevance"`
}

type Result struct {
	TicketID string    `json:"ticket_id"`
	Articles []Article `json:"articles"`
	Found    bool      `json:"found"`
}

var knowledgeBase = []Article{
	{ID: "KB-001", Title: "Настройка сетевого подключения Windows", Summary: "Пошаговая инструкция по настройке сети", Category: "network"},
	{ID: "KB-002", Title: "Устранение неполадок с интернетом", Summary: "Диагностика проблем с доступом в интернет", Category: "network"},
	{ID: "KB-003", Title: "Обновление программного обеспечения", Summary: "Как обновить ПО до последней версии", Category: "software"},
	{ID: "KB-004", Title: "Сброс пароля пользователя", Summary: "Процедура сброса забытого пароля", Category: "access"},
	{ID: "KB-005", Title: "Настройка корпоративной почты", Summary: "Настройка Outlook и других почтовых клиентов", Category: "software"},
	{ID: "KB-006", Title: "Диагностика проблем с оборудованием", Summary: "Проверка состояния жесткого диска и памяти", Category: "hardware"},
	{ID: "KB-007", Title: "Оплата услуг и выставление счетов", Summary: "Информация по биллингу и оплате", Category: "billing"},
	{ID: "KB-008", Title: "Подключение к VPN", Summary: "Настройка удаленного доступа через VPN", Category: "network"},
	{ID: "KB-009", Title: "Установка принтера и драйверов", Summary: "Как установить и настроить принтер", Category: "hardware"},
	{ID: "KB-010", Title: "Восстановление данных после сбоя", Summary: "Восстановление утерянных данных", Category: "software"},
}

func Search(classification Classification) Result {
	rand.Seed(time.Now().UnixNano())

	var articles []Article
	for _, article := range knowledgeBase {
		if classification.Category == article.Category {
			relevance := 0.5 + rand.Float64()*0.5
			if containsKeyword(article, classification.Keywords) {
				relevance += 0.2
			}
			if relevance > 1.0 {
				relevance = 1.0
			}
			articles = append(articles, Article{
				ID:        article.ID,
				Title:     article.Title,
				Summary:   article.Summary,
				Category:  article.Category,
				Relevance: relevance,
			})
		}
	}

	for i := 0; i < len(articles); i++ {
		for j := i + 1; j < len(articles); j++ {
			if articles[j].Relevance > articles[i].Relevance {
				articles[i], articles[j] = articles[j], articles[i]
			}
		}
	}

	if len(articles) > 3 {
		articles = articles[:3]
	}

	return Result{
		TicketID: classification.TicketID,
		Articles: articles,
		Found:    len(articles) > 0,
	}
}

func containsKeyword(article Article, keywords []string) bool {
	for _, kw := range keywords {
		if strings.Contains(strings.ToLower(article.Title), strings.ToLower(kw)) ||
			strings.Contains(strings.ToLower(article.Summary), strings.ToLower(kw)) {
			return true
		}
	}
	return false
}
