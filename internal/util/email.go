package util

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
)

type EmailSender interface {
	SendEmail(subject string, content string, to []string, cc []string, bcc []string, attachFiles []string) error
}

type GmailSender struct {
	name              string
	fromEmailAddress  string
	fromEmailPassword string
	smtpAuthAddress   string
	smtpServerAddress string
}

func NewGmailSender(name string, fromEmailAddress string, fromEmailPassword string, smtpHost string, smtpPort string) EmailSender {
	return &GmailSender{
		name:              name,
		fromEmailAddress:  fromEmailAddress,
		fromEmailPassword: fromEmailPassword,
		smtpAuthAddress:   smtpHost,
		smtpServerAddress: fmt.Sprintf("%s:%s", smtpHost, smtpPort),
	}
}

func (sender *GmailSender) SendEmail(subject string, content string, to []string, cc []string, bcc []string, attachFiles []string) error {
	// Prepare basic message
	// Note: This simple implementation doesn't handle attachments or complex MIME types yet.
	// It assumes plain text/HTML content.
	header := fmt.Sprintf("From: %s <%s>\r\n", sender.name, sender.fromEmailAddress)
	if len(to) > 0 {
		header += fmt.Sprintf("To: %s\r\n", strings.Join(to, ","))
	}
	if len(cc) > 0 {
		header += fmt.Sprintf("Cc: %s\r\n", strings.Join(cc, ","))
	}
	header += fmt.Sprintf("Subject: %s\r\n", subject)
	header += "MIME-Version: 1.0\r\n"
	header += "Content-Type: text/html; charset=\"UTF-8\"\r\n"
	header += "\r\n" + content

	message := []byte(header)

	auth := smtp.PlainAuth("", sender.fromEmailAddress, sender.fromEmailPassword, sender.smtpAuthAddress)

	// Check if we should use implicit TLS (Port 465)
	if strings.HasSuffix(sender.smtpServerAddress, ":465") {
		return sender.sendEmailTLS(auth, to, message)
	}

	// Use standard StartTLS (Ports 25, 587)
	return smtp.SendMail(sender.smtpServerAddress, auth, sender.fromEmailAddress, to, message)
}

func (sender *GmailSender) sendEmailTLS(auth smtp.Auth, to []string, message []byte) error {
	tlsconfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         sender.smtpAuthAddress,
	}

	conn, err := tls.Dial("tcp", sender.smtpServerAddress, tlsconfig)
	if err != nil {
		return err
	}

	c, err := smtp.NewClient(conn, sender.smtpAuthAddress)
	if err != nil {
		return err
	}

	if err = c.Auth(auth); err != nil {
		return err
	}

	if err = c.Mail(sender.fromEmailAddress); err != nil {
		return err
	}

	for _, k := range to {
		if err = c.Rcpt(k); err != nil {
			return err
		}
	}

	w, err := c.Data()
	if err != nil {
		return err
	}

	_, err = w.Write(message)
	if err != nil {
		return err
	}

	err = w.Close()
	if err != nil {
		return err
	}

	return c.Quit()
}
