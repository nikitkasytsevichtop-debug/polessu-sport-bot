package parser

import (
	"os"
	"testing"
	"time"
)

func TestPages(t *testing.T) {
	for _, name := range []string{"ice", "pool", "rowing", "small"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("../../testdata/" + name + ".html")
			if err != nil {
				t.Fatal(err)
			}
			s, err := Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			sunday := s.Dates["2026-12-20"]
			switch name {
			case "ice":
				if len(sunday) != 3 || len(s.Dates["2026-12-19"]) != 3 || sunday[2].End != "21:45" {
					t.Fatal(s)
				}
			case "pool":
				if len(sunday) != 3 || sunday[1].Note != "свободно 8 дорожек, без 1 крайней" {
					t.Fatal(s)
				}
			case "small":
				if s.Closure != "Закрыто на ремонт" {
					t.Fatal(s)
				}
			case "rowing":
				if len(s.Weekly) != 5 || len(s.Weekly[time.Monday]) != 2 || len(s.Weekly[time.Saturday]) != 0 {
					t.Fatal(s)
				}
			}
		})
	}
}
func TestTable(t *testing.T) {
	s, err := Parse([]byte("<div class='field-name-body'><table><tr><th>Время</th><th>Вторник</th><th>Среда</th></tr><tr><td>9:00-10:00</td><td>Дети</td><td>—</td></tr></table></div>"))
	if err != nil || len(s.Weekly) != 1 || s.Weekly[time.Tuesday][0].Start != "09:00" {
		t.Fatal(s, err)
	}
}
func TestBrokenPage(t *testing.T) {
	for _, html := range []string{"", "Понедельник 12:00–13:00", "<div class='field-name-body'>31.02.2026 10:00-10:45</div>", "<div class='field-name-body'>14.12.2026 15:80–16:10</div>"} {
		if _, err := Parse([]byte(html)); err == nil {
			t.Error(html)
		}
	}
}
