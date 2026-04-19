package helper

import (
	"context"
	"errors"
	"fmt"
	"os"

	sib "github.com/sendinblue/APIv3-go-library/v2/lib"
)

func SendEmail(to, subject, body string) error {
	apiKey := os.Getenv("SENDINBLUE_API_KEY")
	senderEmail := os.Getenv("EMAIL_SENDER")
	senderName := os.Getenv("EMAIL_SENDER_NAME")

	if apiKey == "" || senderEmail == "" {
		return errors.New("api_key")
	}

	cfg := sib.NewConfiguration()
	cfg.AddDefaultHeader("api-key", apiKey)
	client := sib.NewAPIClient(cfg)

	ctx := context.Background()

	email := sib.SendSmtpEmail{
		Sender: &sib.SendSmtpEmailSender{
			Name:  senderName,
			Email: senderEmail,
		},
		To: []sib.SendSmtpEmailTo{
			{
				Email: to,
			},
		},
		Subject:     subject,
		HtmlContent: body,
	}

	res, resp, err := client.TransactionalEmailsApi.SendTransacEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("Brevo API xato: %v, Response: %v", err, resp)
	}

	fmt.Printf("📬 Email yuborildi, MessageID: %s\n", res.MessageId)
	return nil
}
