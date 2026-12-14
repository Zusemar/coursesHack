package dashboard

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
)

var ErrNoCourse = errors.New("course not found")

// Courses returns a CSV scoped to a single internal course or a list of all courses.
func Courses(data []byte, id string) ([]byte, string, error) {
	records, err := parse(data)
	if err != nil {
		return nil, "", err
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	reader.Comma = ';'
	keys, err := reader.Read()
	if err != nil {
		return nil, "", err
	}
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	w.UseCRLF = true
	if err = w.Write(keys); err != nil {
		return nil, "", err
	}
	var names []string
	for _, row := range records {
		if row["Срез"] != "Карточка" || row["Тип"] != "course" || row["Регистрация"] != "Внутренняя" || (id != "" && row["Код карточки"] != id) {
			continue
		}
		values := make([]string, len(keys))
		for i, key := range keys {
			values[i] = row[key]
		}
		if err = w.Write(values); err != nil {
			return nil, "", err
		}
		names = append(names, row["Код карточки"])
	}
	if len(names) == 0 {
		return nil, "", ErrNoCourse
	}
	w.Flush()
	if err = w.Error(); err != nil {
		return nil, "", err
	}
	prefix := "/analytics "
	if records[0]["Источник данных"] != "" {
		prefix += "demo "
	}
	caption := fmt.Sprintf("Внутренние курсы · %d\n%s\n\nОдин курс → %scourse %s", len(names), strings.Join(names, " · "), prefix, names[0])
	if len([]rune(caption)) > 850 {
		caption = "Коды курсов в CSV. Пример команды → " + prefix + "course " + names[0]
	}
	if id != "" {
		caption = "Статистика курса · " + id
	}
	if records[0]["Источник данных"] != "" {
		caption = "ДЕМО · " + caption
	}
	return buf.Bytes(), caption, nil
}

func (c *canvas) course(row record) {
	c.box(44, 125, 992, 288, 40, violet)
	label := "ITAM EDUCATION"
	if row["Источник данных"] != "" {
		label += "   /   ДЕМО"
	}
	c.text(85, 199, 900, 33, bg, true, label)
	title := []rune(row["Название"])
	if len(title) > 45 {
		title = append(title[:44], '…')
	}
	c.text(80, 299, 915, 72, bg, true, string(title))
	c.text(84, 366, 900, 36, bg, false, "Сейчас на курсе  ·  "+row.value("Записано сейчас"))
	c.box(44, 440, 992, 374, 36, panel)
	c.text(82, 510, 880, 44, white, true, "Интерес к курсу")
	metrics := []struct {
		key, label string
		col        int
	}{
		{"Увидели", "Увидели", violet}, {"Открыли", "Открыли", blue}, {"Сохранили", "Сохранили", peach}, {"Записались", "Записались", lime},
	}
	ceiling := 1
	for _, m := range metrics {
		ceiling = max(ceiling, row.count(m.key))
	}
	for i, m := range metrics {
		y := 580 + i*61
		c.text(83, y, 280, 35, white, false, m.label)
		c.box(365, y-24, 465, 22, 11, track)
		if width := 465 * row.count(m.key) / ceiling; width > 0 {
			c.box(365, y-24, width, 22, 11, m.col)
		}
		c.text(994, y, -155, 37, white, true, row.value(m.key))
	}
	c.box(44, 839, 992, 206, 36, panel)
	for i, m := range []struct {
		key, label string
		col        int
	}{
		{"CTR (%)", "CTR", violet}, {"Открытие в сохранение (%)", "Сохранили", peach}, {"Открыли и записались (%)", "Записались", lime},
	} {
		x := 85 + 315*i
		c.text(x, 902, 290, 34, muted, false, m.label)
		c.text(x, 975, 283, 60, m.col, true, row.value(m.key))
		note := "из увидевших"
		if i > 0 {
			note = "из открывших"
		}
		c.text(x, 1019, 286, 29, muted, false, note)
	}
	c.text(54, 1130, 955, 44, white, true, "Участие за период")
	for i, m := range [][2]string{{"Посетили", "Были на занятиях, человек"}, {"Посещения", "Всего отметок на занятиях"}, {"Записались после сохранения", "Записались после сохранения"}, {"Отмены", "Отмены записи"}} {
		y := 1206 + i*70
		c.box(55, y-47, 970, 2, 0, track)
		c.text(55, y, 754, 36, white, false, m[1])
		c.text(1023, y, -187, 39, lime, true, row.value(m[0]))
	}
	note := "Данные курса"
	if row["Источник данных"] != "" {
		note = "Синтетические данные"
	}
	c.text(54, 1490, 958, 29, muted, false, note+"   ·   МСК   ·   Прочерк — нет данных")
}
