package schemas

type EmailMessage struct {
	ToEmail string `json:"to_email"`
	Subject string `json:"subject"`
	Content string `json:"content"`
}
