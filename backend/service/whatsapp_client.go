package service

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type WhatsAppClient struct {
	ApiKey  string
	BaseURL string
}

func (w *WhatsAppClient) SendMessage(no string, message string, name string) (SendResult, error) {
	if strings.TrimSpace(w.BaseURL) == "" {
		return SendResult{}, fmt.Errorf("WA_BASE_URL belum dikonfigurasi")
	}
	if strings.TrimSpace(w.ApiKey) == "" {
		return SendResult{}, fmt.Errorf("token instansi/API key WhatsApp kosong")
	}

	form := url.Values{}
	form.Set("target", no)

	finalMessage := PrepareOutboundMessage(PersonalizeMessage(message, name), "whatsapp", DefaultMessageSafetyPolicy())
	form.Set("message", finalMessage)

	req, err := http.NewRequest("POST", w.BaseURL, strings.NewReader(form.Encode()))
	if err != nil {
		return SendResult{}, err
	}

	req.Header.Set("Authorization", w.ApiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return SendResult{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	result := SendResult{StatusCode: resp.StatusCode, ResponseBody: string(body)}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("WA error status %d: %s", resp.StatusCode, string(body))
	}

	return result, nil
}
