package render

import (
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"polessu-sport-bot/internal/schedule"
)

var Weekdays = [...]string{"Воскресенье", "Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота"}
var months = [...]string{"", "января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}

const All = 1<<len(schedule.Facilities) - 1

type View struct {
	Day  time.Time
	Mask int
}

func (v View) Toggle(i int) int {
	bit := 1 << i
	if v.Mask == All {
		return bit
	}
	if v.Mask == bit {
		return All
	}
	return v.Mask ^ bit
}

func Text(v View, s schedule.Snapshot, now time.Time) string {
	var out strings.Builder
	d := v.Day
	fmt.Fprintf(&out, "📅 <b>%s, %d %s</b>", Weekdays[d.Weekday()], d.Day(), months[d.Month()])
	if d.Year() != now.Year() {
		fmt.Fprintf(&out, " %d", d.Year())
	}
	for i, label := range []string{"Вчера", "Сегодня", "Завтра"} {
		if d.Format(time.DateOnly) == now.AddDate(0, 0, i-1).Format(time.DateOnly) {
			out.WriteString(" · " + label)
		}
	}
	var last time.Time
	for i, f := range schedule.Facilities {
		if v.Mask&(1<<i) == 0 {
			continue
		}
		r := s[i]
		link, _ := url.Parse(f.URL)
		fmt.Fprintf(&out, "\n\n%s <b><a href=\"%s\">%s</a></b>", f.Icon, html.EscapeString(link.String()), f.Name)
		if r.Updated.IsZero() {
			out.WriteString("\n⚠️ Источник недоступен")
			continue
		}
		updated := r.Updated.In(now.Location())
		if r.Stale || now.Sub(updated) > 10*time.Minute {
			out.WriteString("\n⚠️ Нет свежих данных · " + updated.Format("02.01.2006 15:04"))
		} else if updated.After(last) {
			last = updated
		}
		rows, note := r.Data.Day(d)
		if note != "" {
			out.WriteString("\n" + html.EscapeString(note))
		}
		prev := ""
		overlap := false
		budget := 760
		for _, row := range rows {
			if row.Start < prev {
				overlap = true
			}
			if row.End > prev {
				prev = row.End
			}
			line := "\n" + row.Start + "–" + row.End
			if row.Note != "" {
				line += " · " + row.Note
			}
			budget -= utf8.RuneCountInString(line)
			if budget < 0 {
				out.WriteString("\n… Полностью на сайте объекта")
				break
			}
			out.WriteString(html.EscapeString(line))
		}
		if overlap {
			out.WriteString("\n⚠️ Время сеансов на сайте пересекается")
		}
	}
	if !last.IsZero() {
		out.WriteString("\n\n<i>Обновлено в " + last.Format("15:04:05") + "</i>")
	}
	return out.String()
}
