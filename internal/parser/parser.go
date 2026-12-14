// Package parser extracts schedules only from the main content of PolesSU pages.
package parser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"polessu-sport-bot/internal/schedule"
)

var (
	dateRE   = regexp.MustCompile(`\b\d{2}\.\d{2}\.20\d{2}\b`)
	slotRE   = regexp.MustCompile(`\b([01]?\d|2[0-3])[.:]([0-5]\d)\s*[-–—−]\s*([01]?\d|2[0-3])[.:]([0-5]\d)\b(?:\s*\(([^()]{1,140})\))?`)
	tailRE   = regexp.MustCompile("(?i)обучени[ея] плавани[юя]|оплатить услуги|оплата услуг|стоимость услуг|срок действия абонемент|в расписании возможны|часы работы касс")
	closedRE = regexp.MustCompile("(?i)закрыт[аы]?|не работает|сеансов нет|нет сеансов|санитарный день|сеансы отменены|выходной")
	days     = []string{"воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница", "суббота"}
	dayRE    = regexp.MustCompile("(?i)" + strings.Join(days, "|"))
)

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }
func slots(text string) []schedule.Session {
	var rows []schedule.Session
	for _, m := range slotRE.FindAllStringSubmatch(text, -1) {
		start, end := fmt.Sprintf("%02s:%s", m[1], m[2]), fmt.Sprintf("%02s:%s", m[3], m[4])
		if end > start {
			rows = append(rows, schedule.Session{Start: start, End: end, Note: clean(m[5])})
		}
	}
	return schedule.Unique(rows)
}

func weekday(s string) time.Weekday {
	for i, d := range days {
		if strings.EqualFold(d, s) {
			return time.Weekday(i)
		}
	}
	return -1
}

// Weekly text may contain ranges or lists of weekdays before a group of sessions.
func weekly(text string, w map[time.Weekday][]schedule.Session) {
	indices := dayRE.FindAllStringIndex(text, -1)
	var group []time.Weekday
	for i, p := range indices {
		day := weekday(text[p[0]:p[1]])
		if len(group) > 0 {
			sep := strings.ToLower(strings.TrimSpace(text[indices[i-1][1]:p[0]]))
			switch sep {
			case "-", "–", "—", "по":
				for d := (group[len(group)-1] + 1) % 7; d != day; d = (d + 1) % 7 {
					group = append(group, d)
				}
			case ",", "и", ", и":
			default:
				group = nil
			}
		}
		group = append(group, day)
		end := len(text)
		if i+1 < len(indices) {
			end = indices[i+1][0]
		}
		rows := slots(text[p[1]:end])
		if len(rows) == 0 {
			continue
		}
		for _, d := range group {
			w[d] = schedule.Unique(append(w[d], rows...))
		}
		group = nil
	}
}

func table(t *goquery.Selection, w map[time.Weekday][]schedule.Session) {
	columns := map[int]time.Weekday{}
	t.Find("tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.ChildrenFiltered("td,th")
		times := slots(clean(cells.First().Text()))
		cells.Each(func(i int, c *goquery.Selection) {
			label := clean(c.Text())
			if day := weekday(label); day >= 0 {
				columns[i] = day
				return
			}
			d, ok := columns[i]
			if !ok || label == "" || label == "-" || label == "—" || label == "–" || closedRE.MatchString(label) {
				return
			}
			for _, r := range times {
				if label != "+" {
					r.Note = label
				}
				w[d] = schedule.Unique(append(w[d], r))
			}
		})
	})
}

func Parse(raw []byte) (schedule.Schedule, error) {
	var s schedule.Schedule
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(raw))
	if err != nil {
		return s, err
	}
	body := doc.Find(".field-name-body").First()
	body.Find("script,style,noscript").Remove()
	body.Find("br,p,div,tr,td,li,h1,h2,h3").BeforeHtml(" ").AfterHtml(" ")
	text := tailRE.Split(clean(body.Text()), 2)[0]
	s.Dates = map[string][]schedule.Session{}
	s.Notes = map[string]string{}
	s.Weekly = map[time.Weekday][]schedule.Session{}
	dates := dateRE.FindAllStringIndex(text, -1)
	for i, p := range dates {
		date, err := time.Parse("02.01.2006", text[p[0]:p[1]])
		if err != nil {
			continue
		}
		key := date.Format(time.DateOnly)
		end := len(text)
		if i+1 < len(dates) {
			end = dates[i+1][0]
		}
		part := text[p[1]:end]
		if rows := slots(part); len(rows) > 0 {
			s.Dates[key] = schedule.Unique(append(s.Dates[key], rows...))
		} else if note := closedRE.FindString(part); note != "" {
			s.Notes[key] = "⛔ " + note
		}
	}
	if len(dates) == 0 {
		body.Find("table").Each(func(_ int, t *goquery.Selection) { table(t, s.Weekly) })
		if len(s.Weekly) == 0 {
			weekly(text, s.Weekly)
		}
		if len(s.Weekly) == 0 && closedRE.MatchString(text) {
			s.Closure = closedRE.FindString(text)
			if strings.Contains(strings.ToLower(text), "ремонт") {
				s.Closure = "Закрыто на ремонт"
			}
		}
	}
	if len(s.Dates)+len(s.Notes)+len(s.Weekly) == 0 && s.Closure == "" {
		return s, errors.New("расписание не распознано")
	}
	return s, nil
}

var client = &http.Client{Timeout: 8 * time.Second}

func Fetch(ctx context.Context, f schedule.Facility) (schedule.Schedule, error) {
	var zero schedule.Schedule
	req, err := http.NewRequestWithContext(ctx, "GET", f.URL, nil)
	if err != nil {
		return zero, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return zero, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	const limit = 3 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return zero, err
	}
	if len(raw) > limit {
		return zero, errors.New("страница больше 3 МБ")
	}
	return Parse(raw)
}
