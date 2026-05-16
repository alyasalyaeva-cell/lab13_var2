package responsegen

import "fmt"

type Article struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Summary   string  `json:"summary"`
	Category  string  `json:"category"`
	Relevance float64 `json:"relevance"`
}

type KBResult struct {
	TicketID string    `json:"ticket_id"`
	Articles []Article `json:"articles"`
	Found    bool      `json:"found"`
}

type Response struct {
	TicketID       string  `json:"ticket_id"`
	Response       string  `json:"response"`
	Confidence     float64 `json:"confidence"`
	RequiresReview bool    `json:"requires_review"`
}

func Generate(result KBResult) Response {
	if !result.Found {
		return Response{
			TicketID: result.TicketID,
			Response: "Уважаемый клиент! Спасибо за обращение. К сожалению, в нашей базе знаний не найдено подходящих решений по вашему вопросу. Пожалуйста, уточните детали проблемы, и мы передадим ваш запрос специалисту.",
			Confidence:     0.3,
			RequiresReview: true,
		}
	}

	bestArticle := result.Articles[0]
	var response string

	switch bestArticle.Category {
	case "network":
		response = fmt.Sprintf("Уважаемый клиент! По вашему вопросу найдена статья «%s». %s. Рекомендуем следовать инструкции для решения проблемы. Если вопрос остался, обратитесь к инженеру сетевого отдела.", bestArticle.Title, bestArticle.Summary)
	case "software":
		response = fmt.Sprintf("Уважаемый клиент! Рекомендуем ознакомиться со статьёй «%s». %s. Если проблема не решится, выполните переустановку программного обеспечения.", bestArticle.Title, bestArticle.Summary)
	case "hardware":
		response = fmt.Sprintf("Уважаемый клиент! По вашему обращению найдена инструкция «%s». %s. В случае отсутствия результата обратитесь в отдел технического обеспечения.", bestArticle.Title, bestArticle.Summary)
	case "billing":
		response = fmt.Sprintf("Уважаемый клиент! По вопросу оплаты найдена статья «%s». %s. Проверьте также раздел личного кабинета.", bestArticle.Title, bestArticle.Summary)
	case "access":
		response = fmt.Sprintf("Уважаемый клиент! Для решения вашего вопроса воспользуйтесь инструкцией «%s». %s. Если доступ не восстановлен, свяжитесь с отделом доступа.", bestArticle.Title, bestArticle.Summary)
	default:
		response = fmt.Sprintf("Уважаемый клиент! Ваш запрос зарегистрирован. Найдена статья «%s». %s. Наш специалист свяжется с вами для уточнения деталей.", bestArticle.Title, bestArticle.Summary)
	}

	confidence := bestArticle.Relevance
	requiresReview := confidence < 0.7

	return Response{
		TicketID:       result.TicketID,
		Response:       response,
		Confidence:     confidence,
		RequiresReview: requiresReview,
	}
}
