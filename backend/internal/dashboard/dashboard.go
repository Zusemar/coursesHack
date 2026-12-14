// Package dashboard renders the same CSV snapshot delivered to the directorate.
package dashboard

import (
	"bytes"
	"encoding/csv"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	bg     = 0x101014
	panel  = 0x1d1d24
	track  = 0x33333e
	white  = 0xf8f8fc
	muted  = 0xb3b3c2
	lime   = 0xd4fa85
	violet = 0xbaabff
	peach  = 0xffaa78
	blue   = 0x80d4ff
)

type canvas struct {
	*image.RGBA
	regular, bold *opentype.Font
	err           error
}

func ink(hex int) *image.Uniform {
	return image.NewUniform(color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255})
}

func (c *canvas) box(x, y, w, h, r, hex int) {
	r = min(r, h/2, w/2)
	fill := ink(hex)
	for i := 0; i < h; i++ {
		pad := 0
		if d := r - min(i, h-i-1); d > 0 {
			pad = r - int(math.Round(math.Sqrt(float64(r*r)-math.Pow(float64(d)-0.5, 2))))
		}
		draw.Draw(c, image.Rect(x+pad, y+i, x+w-pad, y+i+1), fill, image.Point{}, draw.Src)
	}
}

// Negative widths anchor the text at the right edge.
func (c *canvas) text(x, y, width, size, hex int, bold bool, s string) {
	if c.err != nil {
		return
	}
	f := c.regular
	if bold {
		f = c.bold
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72})
	if err != nil {
		c.err = err
		return
	}
	defer face.Close()
	d := font.Drawer{Dst: c, Src: ink(hex), Face: face}
	w := d.MeasureString(s).Ceil()
	limit := max(width, -width)
	if w > limit && size > 20 {
		c.text(x, y, width, max(20, size*limit/w-1), hex, bold, s)
		return
	}
	if width < 0 {
		x -= w
	}
	d.Dot = fixed.P(x, y)
	d.DrawString(s)
}

type record map[string]string

func (r record) count(key string) int { n, _ := strconv.Atoi(r[key]); return n }
func (r record) value(key string) string {
	v := r[key]
	if v == "" {
		return "—"
	}
	if strings.HasSuffix(key, "(%)") {
		return strings.ReplaceAll(strings.TrimSuffix(v, ".0"), ".", ",") + "%"
	}
	return v
}

func parse(data []byte) ([]record, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, errors.New("dashboard: missing totals")
	}
	var result []record
	for _, cells := range rows[1:] {
		row := record{}
		for i, key := range rows[0] {
			row[key] = cells[i]
		}
		result = append(result, row)
	}
	return result, nil
}

func Render(data []byte) ([]byte, error) {
	records, err := parse(data)
	if err != nil {
		return nil, err
	}
	var total record
	var categories []record
	for _, row := range records {
		switch row["Срез"] {
		case "Карточка":
			if len(records) == 1 && row["Тип"] == "course" {
				total = row
			}
		case "Всего":
			total = row
		case "Категория":
			categories = append(categories, row)
		}
	}
	if total == nil {
		return nil, errors.New("dashboard: invalid report")
	}
	from, err := time.Parse(time.DateOnly, total["С"])
	if err != nil {
		return nil, err
	}
	to, err := time.Parse(time.DateOnly, total["По"])
	if err != nil {
		return nil, err
	}
	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	c := canvas{RGBA: image.NewRGBA(image.Rect(0, 0, 1080, 1520)), regular: regular, bold: bold}
	c.box(0, 0, 1080, 1520, 0, bg)
	c.text(48, 85, 200, 60, white, true, "itam")
	c.box(176, 73, 12, 12, 6, lime)
	c.text(212, 81, 380, 36, muted, false, "Аналитика")
	c.text(1030, 80, -450, 35, white, true, from.Format("02.01.06")+"  —  "+to.Format("02.01.06"))
	if total["Срез"] == "Карточка" {
		c.course(total)
		return c.encode()
	}
	c.box(44, 125, 992, 288, 40, lime)
	c.text(84, 193, 670, 40, bg, true, "Активные за период")
	width := 525
	if total["Источник данных"] != "" {
		width = 300
	}
	c.text(78, 352, width, 144, bg, true, total.value("Активные за период"))
	for i, key := range []string{"DAU", "WAU", "MAU"} {
		y := 208 + i*70
		c.text(660, y, 118, 36, bg, false, key)
		c.text(988, y, -200, 46, bg, true, total.value(key))
	}
	if total["Источник данных"] != "" {
		c.box(395, 306, 210, 62, 31, bg)
		c.text(436, 350, 140, 36, lime, true, "ДЕМО")
	}
	c.box(44, 440, 992, 405, 36, panel)
	c.text(82, 506, 600, 44, white, true, "Действия в каталоге")
	c.text(995, 505, -295, 34, violet, true, "CTR  "+total.value("CTR (%)"))
	metrics := []struct {
		key, label string
		col        int
	}{
		{"Увидели", "Увидели карточку", violet}, {"Открыли", "Открыли", blue},
		{"Сохранили", "Сохранили", lime}, {"Перешли к организатору", "Перешли на сайт", peach}, {"Записались", "Записались", white},
	}
	ceiling := 1
	for _, m := range metrics {
		ceiling = max(ceiling, total.count(m.key))
	}
	for i, m := range metrics {
		y := 574 + i*56
		c.text(84, y, 336, 34, white, false, m.label)
		c.box(435, y-23, 408, 20, 10, track)
		w := 408 * total.count(m.key) / ceiling
		if w > 0 {
			c.box(435, y-23, w, 20, 10, m.col)
		}
		c.text(992, y, -134, 36, white, true, total.value(m.key))
	}
	c.box(44, 871, 992, 204, 36, panel)
	for i, m := range []struct {
		key, label string
		col        int
	}{
		{"Новые профили", "Новички", white}, {"Активация новичков (%)", "Активация", lime}, {"D1 (%)", "Возврат D1", violet}, {"D7 (%)", "Возврат D7", violet},
	} {
		x := 80 + i*241
		c.text(x, 945, 213, 32, muted, false, m.label)
		c.text(x, 1029, 208, 55, m.col, true, total.value(m.key))
	}
	c.text(54, 1162, 450, 42, white, true, "По категориям")
	c.text(747, 1162, -217, 32, muted, false, "Открыли")
	c.text(1023, 1162, -242, 32, muted, false, "Сохранили")
	sort.SliceStable(categories, func(i, j int) bool {
		return categories[i].count("Открыли") > categories[j].count("Открыли")
	})
	labels := map[string]string{"course": "Курсы", "internship": "Стажировки", "meetup": "Митапы", "hackathon": "Хакатоны"}
	for i, row := range categories[:min(4, len(categories))] {
		y := 1234 + i*62
		c.box(55, y-44, 970, 2, 0, track)
		name := labels[row["Тип"]]
		if name == "" {
			name = "Другие"
		}
		c.text(55, y, 460, 35, white, false, name)
		c.text(747, y, -213, 36, blue, true, row.value("Открыли"))
		c.text(1023, y, -213, 36, lime, true, row.value("Сохранили"))
	}
	if len(categories) == 0 {
		c.text(54, 1266, 935, 34, muted, false, "Нет данных по категориям")
	}
	note := "Уникальные пользователи   ·   МСК   ·   Прочерк — нет данных"
	if total["Источник данных"] != "" {
		note = "Синтетические данные   ·   МСК   ·   Прочерк — нет данных"
	}
	c.text(54, 1490, 972, 29, muted, false, note)
	return c.encode()
}

func (c *canvas) encode() ([]byte, error) {
	if c.err != nil {
		return nil, c.err
	}
	var out bytes.Buffer
	err := png.Encode(&out, c.RGBA)
	return out.Bytes(), err
}
