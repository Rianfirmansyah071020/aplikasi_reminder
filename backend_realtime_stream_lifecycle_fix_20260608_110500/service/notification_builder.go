package service

import (
	"bytes"
	"manajemen_message/dto"
	"text/template"
)

func BuildNotificationMessage(data dto.NotificationData) (string, error) {
	tmpl, err := template.New("notification").Parse(DefaultNotificationTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer

	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
