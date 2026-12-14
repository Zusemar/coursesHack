package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"time"
)

// Telegram renders each example as a copyable command, including arguments.
func (b *Bot) analyticsHelp(ctx context.Context, id int64, now time.Time, notice string) error {
	heading := "<b>ITAM · Аналитика</b>"
	if notice != "" {
		heading = html.EscapeString(notice) + "\n\n" + heading
	}
	text := fmt.Sprintf(`%s
Скопируй команду целиком и отправь в этот чат.

<b>Общий дашборд и CSV</b>
<code>/analytics</code>  ·  7 дней
<code>/analytics 1</code>  ·  сегодня
<code>/analytics 30</code>  ·  30 дней

<b>Внутренние курсы</b>
<code>/analytics courses</code>  ·  таблица и коды
<code>/analytics course backend-golang 30</code>
Замени backend-golang кодом из таблицы.

<b>Свои даты</b>
<code>/analytics %s %s</code>
В конце любой команды укажи число дней от 1 до 366 или две даты. Обе даты включены, время московское.

<b>Демо · синтетические данные</b>
<code>/analytics demo</code>
<code>/analytics demo courses</code>
<code>/analytics demo course backend-golang 7</code>
Демо охватывает последние 60 дней.

<code>/analytics_help</code>  ·  открыть подсказку`, heading, now.AddDate(0, 0, -13).Format(time.DateOnly), now.Format(time.DateOnly))
	data, err := json.Marshal(map[string]any{"chat_id": id, "text": text, "parse_mode": "HTML"})
	if err != nil {
		return err
	}
	return b.post(ctx, "sendMessage", "application/json", bytes.NewReader(data))
}
