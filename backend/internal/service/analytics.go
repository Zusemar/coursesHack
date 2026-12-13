package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"strings"
	"time"
)

type ReportReader interface {
	Report(context.Context, time.Time, time.Time) ([][]string, error)
}

type ReportWindow struct{ From, Until time.Time }

func ParseReportWindow(from, to string, zone *time.Location) (ReportWindow, error) {
	a, e1 := time.ParseInLocation(time.DateOnly, from, zone)
	b, e2 := time.ParseInLocation(time.DateOnly, to, zone)
	if e1 != nil || e2 != nil || a.Year() < 1 || b.Before(a) || !b.Before(a.AddDate(0, 0, 366)) {
		return ReportWindow{}, errors.New("укажите даты с начала по конец периода включительно, до 366 дней")
	}
	return ReportWindow{a, b.AddDate(0, 0, 1)}, nil
}

var reportColumns = []string{"С", "По", "Срез", "Тип", "Код карточки", "Название", "Тема", "Организатор", "Регистрация", "Новые профили", "Активированные новички", "Вовлечённые", "Открыли", "Сохранили", "Записались", "Записались после сохранения", "Отмены", "Перешли к организатору", "Записано сейчас", "Вместимость", "Свободно", "Активация новичков (%)", "Сохранение в запись (%)", "Заполненность (%)", "Сохранили внутренние карточки", "Посещения"}

func (p ReportWindow) CSV(ctx context.Context, store ReportReader) ([]byte, error) {
	rows, err := store.Report(ctx, p.From, p.Until)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	w.UseCRLF = true
	if err := w.Write(reportColumns); err != nil {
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
		if err := w.Write(record); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
