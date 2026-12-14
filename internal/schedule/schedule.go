package schedule

import (
	"sort"
	"time"
)

type Facility struct{ ID, Icon, Name, URL string }

var Facilities = [...]Facility{
	{"ice", "⛸", "Ледовая арена", "https://www.polessu.by/ледовая-арена-полесгу"},
	{"pool", "🏊", "Большой бассейн", "https://www.polessu.by/большой-бассейн"},
	{"small", "🌊", "Малый бассейн", "https://www.polessu.by/малый-бассейн"},
	{"rowing", "🚣", "Гребная база", "https://www.polessu.by/расписание-работы-тренажерного-зала-и-зала-штанги-гребная-база-№1"},
}

type Session struct{ Start, End, Note string }
type Schedule struct {
	Dates   map[string][]Session
	Weekly  map[time.Weekday][]Session
	Notes   map[string]string
	Closure string
}
type Result struct {
	Data    Schedule
	Updated time.Time
	Stale   bool
}
type Snapshot [len(Facilities)]Result

func (s Schedule) Day(day time.Time) ([]Session, string) {
	key := day.Format(time.DateOnly)
	if s.Closure != "" {
		return nil, "⛔ " + s.Closure
	}
	if note := s.Notes[key]; note != "" {
		return nil, note
	}
	rows := s.Dates[key]
	if len(rows) == 0 {
		rows = s.Weekly[day.Weekday()]
	}
	if len(rows) > 0 {
		return rows, ""
	}
	if len(s.Weekly) > 0 {
		return nil, "В этот день сеансов нет"
	}
	return nil, "Расписание на эту дату не опубликовано"
}

func Unique(rows []Session) []Session {
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Start < rows[j].Start })
	seen := map[Session]bool{}
	out := rows[:0]
	for _, r := range rows {
		if !seen[r] {
			out = append(out, r)
			seen[r] = true
		}
	}
	return out
}
