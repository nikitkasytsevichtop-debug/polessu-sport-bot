package render

import (
	"polessu-sport-bot/internal/schedule"
	"strings"
	"testing"
	"time"
)

func TestDisplay(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	var s schedule.Snapshot
	s[0] = schedule.Result{Updated: now, Stale: true, Data: schedule.Schedule{Dates: map[string][]schedule.Session{
		"2026-12-14": {{Start: "10:00", End: "11:00", Note: "<5 & 6>"}, {Start: "10:45", End: "11:30"}},
	}}}
	v := View{now, 1}
	raw := Text(v, s, now)
	for _, want := range []string{"&lt;5 &amp; 6&gt;", "пересекается", "Нет свежих данных", "Сегодня"} {
		if !strings.Contains(raw, want) {
			t.Error(raw)
		}
	}
	if strings.Contains(raw, "бассейн") || v.Toggle(0) != All || v.Toggle(1) != 3 {
		t.Fail()
	}
	v.Day = now.AddDate(0, 0, 1)
	if !strings.Contains(Text(v, s, now), "не опубликовано") {
		t.Fail()
	}
}
