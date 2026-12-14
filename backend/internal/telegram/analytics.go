package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/dashboard"
	"github.com/Zusemar/coursesHack/backend/internal/service"
)

type update struct {
	ID      int64 `json:"update_id"`
	Message struct {
		From struct{ ID int64 }
		Chat struct {
			ID   int64
			Type string
		}
		Text string
		Date int64
	}
}

func (b *Bot) nextUpdates(ctx context.Context, offset int64) ([]update, error) {
	url := b.apiBase + "/bot" + b.token + "/getUpdates?timeout=5&limit=10&offset=" + strconv.FormatInt(offset, 10)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.New("invalid request")
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, errors.New("telegram unavailable")
	}
	defer resp.Body.Close()
	var out struct {
		OK     bool
		Result []update
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out) != nil || !out.OK {
		return nil, fmt.Errorf("getUpdates HTTP %d", resp.StatusCode)
	}
	return out.Result, nil
}

// Only one process may consume updates for this dedicated bot.
func (b *Bot) PollAnalytics(ctx context.Context, store service.ReportReader, allowed map[int64]bool, zone *time.Location) {
	var offset int64
	log.Print("analytics: polling started")
	for ctx.Err() == nil {
		batch, err := b.nextUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("analytics: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(15 * time.Second):
			}
			continue
		}
		for _, u := range batch {
			if ctx.Err() != nil {
				return
			}
			if err := b.process(ctx, store, allowed, u, time.Now().In(zone)); err != nil {
				log.Print("analytics: command failed")
			}
			offset = u.ID + 1
		}
	}
}

func (b *Bot) process(ctx context.Context, store service.ReportReader, allowed map[int64]bool, u update, now time.Time) error {
	m := u.Message
	if m.Chat.Type != "private" || m.Chat.ID != m.From.ID || !allowed[m.From.ID] || now.Unix()-m.Date > 600 {
		return nil
	}
	fields := strings.Fields(m.Text)
	if len(fields) > 0 && fields[0] == "/analytics_help" {
		return b.analyticsHelp(ctx, m.Chat.ID, now, "")
	}
	if len(fields) == 0 || fields[0] != "/analytics" {
		return nil
	}
	args := fields[1:]
	demo := len(args) > 0 && args[0] == "demo"
	if demo {
		args = args[1:]
	}
	if len(args) > 0 && (args[0] == "help" || args[0] == "?") {
		return b.analyticsHelp(ctx, m.Chat.ID, now, "")
	}
	courses := len(args) > 0 && (args[0] == "courses" || args[0] == "course")
	courseID := ""
	if courses {
		if args[0] == "course" {
			if len(args) < 2 {
				return b.analyticsHelp(ctx, m.Chat.ID, now, "После course нужен код курса. Его можно найти в таблице курсов.")
			}
			courseID = args[1]
			args = args[2:]
		} else {
			args = args[1:]
		}
	}
	window, err := commandWindow(args, now)
	window.Demo = demo
	if err != nil {
		return b.analyticsHelp(ctx, m.Chat.ID, now, "Не удалось разобрать команду. Проверь порядок аргументов и даты.")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, caption, err := window.Export(ctx, store)
	if err != nil {
		return b.Send(ctx, m.Chat.ID, "Не удалось собрать отчёт. Попробуй позже.", "")
	}
	name := window.Filename()
	if courses {
		data, caption, err = dashboard.Courses(data, courseID)
		if errors.Is(err, dashboard.ErrNoCourse) {
			if courseID == "" {
				return b.analyticsHelp(ctx, m.Chat.ID, now, "За этот период нет внутренних курсов в отчёте. Для примера отправь /analytics demo courses.")
			}
			return b.analyticsHelp(ctx, m.Chat.ID, now, "Курс не найден. Проверь его код и режим отчёта. Для примера отправь /analytics demo course backend-golang 7.")
		}
		if err != nil {
			return err
		}
		name = "courses-" + name
		caption += "\n\nВсе команды · /analytics_help"
		if courseID == "" {
			return b.SendDocument(ctx, m.Chat.ID, name, data, caption)
		}
	}
	// The spreadsheet is still delivered if rendering or photo upload fails.
	photo, photoErr := dashboard.Render(data)
	if photoErr == nil {
		photoErr = b.sendFile(ctx, m.Chat.ID, "sendPhoto", "photo", strings.TrimSuffix(name, ".csv")+".png", photo, "")
	}
	if photoErr == nil && !courses {
		caption = "Подробная статистика по карточкам и категориям\nВсе команды · /analytics_help"
		if window.Demo {
			caption = "ДЕМО · " + caption
		}
	} else if photoErr != nil {
		log.Print("analytics: dashboard unavailable, sending CSV with summary")
	}
	if err = b.SendDocument(ctx, m.Chat.ID, name, data, caption); err != nil {
		return err
	}
	log.Print("analytics: Telegram accepted report")
	return nil
}

func commandWindow(args []string, now time.Time) (service.ReportWindow, error) {
	if len(args) == 2 {
		return service.ParseReportWindow(args[0], args[1], now.Location())
	}
	days := 7
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || len(args) != 1 || n < 1 || n > 366 {
			return service.ReportWindow{}, errors.New("invalid period")
		}
		days = n
	}
	return service.ParseReportWindow(now.AddDate(0, 0, 1-days).Format(time.DateOnly), now.Format(time.DateOnly), now.Location())
}
