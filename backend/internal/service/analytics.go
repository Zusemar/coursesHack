package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"time"
)

type ReportReader interface {
	Report(context.Context, time.Time, time.Time, bool) ([][]string, error)
}

type ReportWindow struct {
	From, Until time.Time
	Demo        bool
}

func (p ReportWindow) Filename() string {
	prefix := "itam-"
	if p.Demo {
		prefix = "itam-demo-"
	}
	return prefix + p.From.Format(time.DateOnly) + "-" + p.Until.AddDate(0, 0, -1).Format(time.DateOnly) + ".csv"
}

func ParseReportWindow(from, to string, zone *time.Location) (ReportWindow, error) {
	a, e1 := time.ParseInLocation(time.DateOnly, from, zone)
	b, e2 := time.ParseInLocation(time.DateOnly, to, zone)
	if e1 != nil || e2 != nil || a.Year() < 1 || b.Before(a) || !b.Before(a.AddDate(0, 0, 366)) {
		return ReportWindow{}, errors.New("укажите даты с начала по конец периода включительно, до 366 дней")
	}
	return ReportWindow{From: a, Until: b.AddDate(0, 0, 1)}, nil
}

var reportColumns = []string{"С", "По", "Срез", "Тип", "Код карточки", "Название", "Тема", "Организатор", "Регистрация", "Новые профили", "Активированные новички", "Вовлечённые", "Открыли", "Сохранили", "Записались", "Записались после сохранения", "Отмены", "Перешли к организатору", "Записано сейчас", "Вместимость", "Свободно", "Активация новичков (%)", "Сохранение в запись (%)", "Заполненность (%)", "Сохранили внутренние карточки", "Посещения", "Увидели", "CTR (%)", "Открытие в сохранение (%)", "Открытие в переход (%)", "Активные за период", "DAU", "WAU", "MAU", "D1 (%)", "D7 (%)", "Разделы по людям", "База D1", "База D7", "Посетили", "Открыли и записались (%)"}

func (p ReportWindow) CSV(ctx context.Context, store ReportReader) ([]byte, error) {
	data, _, err := p.Export(ctx, store)
	return data, err
}

// Export builds the attachment and its Telegram caption from the same snapshot.
func (p ReportWindow) Export(ctx context.Context, store ReportReader) ([]byte, string, error) {
	rows, err := store.Report(ctx, p.From, p.Until, p.Demo)
	if err != nil {
		return nil, "", err
	}
	data, err := encodeReport(p, rows)
	if err != nil {
		return nil, "", err
	}
	if len(rows) == 0 || rows[0][0] != "Всего" {
		return nil, "", errors.New("missing analytics totals")
	}
	// Rows omit the two dates prepended by encodeReport.
	const (
		slice          = 0
		kind           = 1
		newProfiles    = 7
		activated      = 8
		viewed         = 10
		saved          = 11
		registered     = 12
		outbound       = 15
		activationRate = 19
		visits         = 23
	)
	total := rows[0]
	activation := "нет новых профилей"
	if total[activationRate] != "" {
		activation = total[activationRate] + "%"
	}
	percent := func(i int) string {
		if total[i] == "" {
			return "—"
		}
		return total[i] + "%"
	}
	sections := total[34]
	if sections == "" {
		sections = "—"
	}
	caption := fmt.Sprintf(`ITAM · %s — %s МСК

Новые профили · %s
Активировались · %s (%s)

Открыли карточки · %s
Сохранили · %s
Записались · %s
Перешли к организатору · %s
Посещений по чекинам · %s

По категориям · открыли / сохранили / перешли`, p.From.Format("02.01.2006"), p.Until.AddDate(0, 0, -1).Format("02.01.2006"), total[newProfiles], total[activated], activation, total[viewed], total[saved], total[registered], total[outbound], total[visits])
	labels := map[string]string{"course": "Курсы", "hackathon": "Хакатоны", "meetup": "Митапы", "internship": "Стажировки"}
	for _, row := range rows {
		if label := labels[row[kind]]; row[slice] == "Категория" && label != "" {
			caption += fmt.Sprintf("\n%s · %s / %s / %s", label, row[viewed], row[saved], row[outbound])
		}
	}
	caption += fmt.Sprintf(`

Активные за период · %s
DAU / WAU / MAU · %s / %s / %s
Возврат D1 / D7 · %s / %s
Увидели · %s · CTR %s
Из открытий в сохранение · %s
В переход к организатору · %s
Разделы · %s
Прочерк означает, что пока нет данных`, total[28], total[29], total[30], total[31], percent(32), percent(33), total[24], percent(25), percent(26), percent(27), sections)
	caption += "\n\nЛюди уникальны, посещения по отметкам. Переход не означает отклик. Без демо-карточек."
	if p.Demo {
		caption = "ДЕМО · Синтетические данные\n" + strings.TrimSuffix(caption, " Без демо-карточек.")
	}
	return data, caption, nil
}

func encodeReport(p ReportWindow, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	w.UseCRLF = true
	columns := reportColumns
	if p.Demo {
		columns = append(append([]string{}, columns...), "Источник данных")
	}
	if err := w.Write(columns); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if len(row)+2 != len(reportColumns) {
			return nil, errors.New("invalid analytics row")
		}
		record := []string{p.From.Format(time.DateOnly), p.Until.AddDate(0, 0, -1).Format(time.DateOnly)}
		for _, value := range row {
			clean := strings.TrimSpace(value)
			if len(clean) > 0 && strings.ContainsRune("=+-@", rune(clean[0])) {
				value = "'" + value
			}
			record = append(record, value)
		}
		if p.Demo {
			record = append(record, "ДЕМО · Синтетические данные")
		}
		if err := w.Write(record); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
