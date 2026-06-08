package service

import (
	"bytes"
	"manajemen_message/dto"
	"strings"
	"text/template"
)

func BuildNotificationMessage(data dto.NotificationData) (string, error) {
	data.Recipient = strings.TrimSpace(data.Recipient)
	data.Message = NormalizeChatText(data.Message)
	data.ActionText = NormalizeChatText(data.ActionText)
	data.ActionURL = strings.TrimSpace(data.ActionURL)
	data.Date = strings.TrimSpace(data.Date)
	data.Status = strings.TrimSpace(data.Status)
	data.Footer = NormalizeChatText(data.Footer)
	data.Organization = strings.TrimSpace(data.Organization)

	tmpl, err := template.New("message").Parse(DefaultMessageTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return NormalizeChatText(buf.String()), nil
}
