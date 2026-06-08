package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"manajemen_message/utils"
	"net/http"
	"strings"
	"time"
)

type TelegramClient struct {
	Token string
}

type telegramAPIResponse struct {
	OK          bool            `json:"ok"`
	ErrorCode   int             `json:"error_code,omitempty"`
	Description string          `json:"description,omitempty"`
	Result      json.RawMessage `json:"result,omitempty"`
}

func (t *TelegramClient) apiURL(method string) (string, error) {
	token := utils.NormalizeTelegramBotToken(t.Token)
	if token == "" {
		return "", fmt.Errorf("CONFIG_ERROR_TOKEN_EMPTY: token bot Telegram instansi belum dikonfigurasi")
	}
	if !utils.IsValidTelegramBotToken(token) {
		return "", fmt.Errorf("CONFIG_ERROR_TOKEN_INVALID: format token Telegram tidak valid. Simpan token mentah dari BotFather tanpa awalan bot")
	}
	return fmt.Sprintf("https://api.telegram.org/bot%s/%s", token, method), nil
}

func (t *TelegramClient) postJSON(method string, payload any) (SendResult, error) {
	apiURL, err := t.apiURL(method)
	if err != nil {
		return SendResult{}, err
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return SendResult{}, err
	}

	req, err := http.NewRequest(http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return SendResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return SendResult{}, fmt.Errorf("TELEGRAM_NETWORK_ERROR: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	result := SendResult{StatusCode: resp.StatusCode, ResponseBody: string(respBody)}

	var apiResp telegramAPIResponse
	_ = json.Unmarshal(respBody, &apiResp)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		description := strings.TrimSpace(apiResp.Description)
		if description == "" {
			description = strings.TrimSpace(string(respBody))
		}
		return result, fmt.Errorf("%s: telegram HTTP %d: %s", utils.TelegramErrorCode(resp.StatusCode, string(respBody)), resp.StatusCode, description)
	}

	if !apiResp.OK {
		description := strings.TrimSpace(apiResp.Description)
		if description == "" {
			description = "Telegram API mengembalikan ok=false"
		}
		return result, fmt.Errorf("%s: %s", utils.TelegramErrorCode(apiResp.ErrorCode, description), description)
	}

	return result, nil
}

func (t *TelegramClient) GetMe() (SendResult, error) {
	return t.postJSON("getMe", map[string]any{})
}

func (t *TelegramClient) SendMessage(chatID string, message string, name string) (SendResult, error) {
	chatID = strings.TrimSpace(chatID)
	if chatID == "" || chatID == "0" {
		return SendResult{}, fmt.Errorf("TARGET_CHAT_ID_EMPTY: chat_id Telegram tujuan belum diisi")
	}

	message = strings.TrimSpace(message)
	name = strings.TrimSpace(name)
	finalMessage := PrepareOutboundMessage(PersonalizeMessage(message, name), "telegram", DefaultMessageSafetyPolicy())

	payload := map[string]any{
		"chat_id": chatID,
		"text":    finalMessage,
		// Tidak memakai parse_mode agar dynamic value aman dan tidak gagal karena karakter Markdown/HTML.
		"disable_web_page_preview": true,
	}

	return t.postJSON("sendMessage", payload)
}
