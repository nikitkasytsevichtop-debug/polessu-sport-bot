package telegram

import (
	"context"
	"fmt"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"net/http"
	"net/http/httptest"
	"path"
	"polessu-sport-bot/internal/cache"
	"polessu-sport-bot/internal/config"
	"polessu-sport-bot/internal/render"
	"polessu-sport-bot/internal/schedule"
	"strings"
	"testing"
	"time"
)

func TestNavigation(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 59, 59, 0, time.UTC).In(config.Minsk)
	v := render.View{Day: now, Mask: render.All}
	keys := keyboard(v).InlineKeyboard
	for _, b := range []button{keys[0][1], keys[0][2]} {
		view, r, ok := decode(b.CallbackData, now.Add(time.Second))
		if !ok || r || view.Day.Format(time.DateOnly) != "2027-01-01" {
			t.Fatal(view)
		}
	}
	view, r, ok := decode(keys[1][1].CallbackData, now)
	if !ok || r || view.Mask != 1 {
		t.Fatal(view)
	}
	for _, s := range []string{"", "d:today:0", "d:today:16", "r:x:2", "x:today:1"} {
		if _, _, ok := decode(s, now); ok {
			t.Error(s)
		}
	}
}
func TestPrivateBot(t *testing.T) {
	calls := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method := path.Base(r.URL.Path)
		calls <- method
		if method == "answerCallbackQuery" {
			fmt.Fprint(w, `{"ok":true,"result":true}`)
			return
		}
		if r.FormValue("chat_id") != "42" || !strings.Contains(r.FormValue("reply_markup"), "inline_keyboard") || !strings.Contains(r.FormValue("text"), "Ледовая арена") {
			t.Error("wrong message")
		}
		if method == "editMessageText" && (r.FormValue("message_id") != "7" || strings.Contains(r.FormValue("text"), "бассейн")) {
			t.Error("wrong edit")
		}
		fmt.Fprint(w, `{"ok":true,"result":{"message_id":7}}`)
	}))
	defer srv.Close()
	b, err := bot.New("1:test", bot.WithSkipGetMe(), bot.WithServerURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	c, err := cache.Open(t.TempDir(), func(context.Context, schedule.Facility) (schedule.Schedule, error) {
		return schedule.Schedule{Closure: "Ремонт"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	c.Refresh(ctx)
	h := Handler{42, c}
	m := &models.Message{ID: 7, From: &models.User{ID: 99}, Chat: models.Chat{ID: 42, Type: models.ChatTypePrivate}, Text: "/start"}
	h.Handle(ctx, b, &models.Update{Message: m})
	m.From.ID = 42
	m.Chat.Type = models.ChatTypeGroup
	h.Handle(ctx, b, &models.Update{Message: m})
	m.Chat.Type = models.ChatTypePrivate
	q := &models.CallbackQuery{ID: "test", From: models.User{ID: 99}, Data: "d:today:1", Message: models.MaybeInaccessibleMessage{Message: m}}
	h.Handle(ctx, b, &models.Update{CallbackQuery: q})
	if len(calls) != 0 {
		t.Fatal("unauthorized")
	}
	h.Handle(ctx, b, &models.Update{Message: m})
	q.From.ID = 42
	h.Handle(ctx, b, &models.Update{CallbackQuery: q})
	if len(calls) != 3 || <-calls != "sendMessage" || <-calls != "answerCallbackQuery" || <-calls != "editMessageText" {
		t.Fatal("unexpected API calls")
	}
}
