package dashboard

import (
	"bytes"
	"errors"
	"image/png"
	"strings"
	"testing"
)

func TestCourses(t *testing.T) {
	data := []byte("С;По;Срез;Тип;Код карточки;Название;Регистрация;Источник данных\n" +
		"2026-12-01;2026-12-07;Всего;;;;;ДЕМО\n" +
		"2026-12-01;2026-12-07;Карточка;course;go;Go;Внутренняя;ДЕМО\n" +
		"2026-12-01;2026-12-07;Карточка;course;ui;Дизайн;Внутренняя;ДЕМО\n" +
		"2026-12-01;2026-12-07;Карточка;course;other;Other;Внешняя;ДЕМО\n")
	all, caption, err := Courses(data, "")
	if err != nil || !strings.Contains(caption, "/analytics demo course go") || bytes.Contains(all, []byte("other")) || !bytes.Contains(all, []byte("Дизайн")) {
		t.Fatal(caption, err)
	}
	one, caption, err := Courses(data, "go")
	if err != nil || !strings.HasPrefix(caption, "ДЕМО") || bytes.Contains(one, []byte("Дизайн")) {
		t.Fatal(caption, err)
	}
	img, err := Render(one)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = png.Decode(bytes.NewReader(img)); err != nil {
		t.Fatal(err)
	}
	if _, _, err = Courses(data, "other"); !errors.Is(err, ErrNoCourse) {
		t.Fatal(err)
	}
}
