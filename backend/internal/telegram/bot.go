// Package telegram sends messages through the Telegram Bot API.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
)

const DefaultAPIBase = "https://api.telegram.org"

// Bot implements service.Sender. The token is never included in returned errors.
type Bot struct {
	token   string
	apiBase string
	client  *http.Client
}

func NewBot(token, apiBase string) *Bot {
	if apiBase == "" {
		apiBase = DefaultAPIBase
	}
	return &Bot{token: token, apiBase: strings.TrimRight(apiBase, "/"), client: &http.Client{Timeout: 10 * time.Second}}
}

type inlineButton struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

type sendMessageRequest struct {
	ChatID             int64  `json:"chat_id"`
	Text               string `json:"text"`
	LinkPreviewOptions struct {
		IsDisabled bool `json:"is_disabled"`
	} `json:"link_preview_options"`
	ReplyMarkup *struct {
		InlineKeyboard [][]inlineButton `json:"inline_keyboard"`
	} `json:"reply_markup,omitempty"`
}

type apiResponse struct {
	OK          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
}

func (b *Bot) Send(ctx context.Context, chatID int64, text, buttonURL string) error {
	body := sendMessageRequest{ChatID: chatID, Text: text}
	body.LinkPreviewOptions.IsDisabled = true
	if buttonURL != "" {
		body.ReplyMarkup = &struct {
			InlineKeyboard [][]inlineButton `json:"inline_keyboard"`
		}{InlineKeyboard: [][]inlineButton{{{Text: "Открыть в ITAM", URL: buttonURL}}}}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.apiBase+"/bot"+b.token+"/sendMessage", bytes.NewReader(payload))
	if err != nil {
		return errors.New("telegram: build request")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		// *url.Error contains the request URL with the token.
		return errors.New("telegram: request failed")
	}
	defer resp.Body.Close()
	var result apiResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result); err != nil {
		return fmt.Errorf("telegram: HTTP %d", resp.StatusCode)
	}
	if result.OK {
		return nil
	}
	// 403: bot was blocked or never started; 400 "chat not found": no private chat with the user.
	if result.ErrorCode == http.StatusForbidden ||
		(result.ErrorCode == http.StatusBadRequest && strings.Contains(strings.ToLower(result.Description), "chat not found")) {
		return fmt.Errorf("%w: %s", service.ErrRecipientUnavailable, result.Description)
	}
	return fmt.Errorf("telegram: %d %s", result.ErrorCode, result.Description)
}
