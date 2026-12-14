package telegram

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"polessu-sport-bot/internal/cache"
	"polessu-sport-bot/internal/config"
	"polessu-sport-bot/internal/render"
	"polessu-sport-bot/internal/schedule"
)

type Handler struct {
	Owner int64
	Cache *cache.Store
}
type button = models.InlineKeyboardButton

func keyboard(v render.View) *models.InlineKeyboardMarkup {
	makeButton := func(label, action, date string, mask int) button {
		return button{Text: label, CallbackData: action + ":" + date + ":" + strconv.Itoa(mask)}
	}
	step := func(delta int, label string) button {
		day := v.Day.AddDate(0, 0, delta)
		return makeButton(strings.Replace(label, "#", day.Format("02.01"), 1), "d", day.Format(time.DateOnly), v.Mask)
	}
	key := v.Day.Format(time.DateOnly)
	all := "Все"
	if v.Mask == render.All {
		all = "✓ Все"
	}
	filters := []button{makeButton(all, "d", key, render.All)}
	for i, f := range schedule.Facilities {
		label := f.Icon
		if v.Mask != render.All && v.Mask&(1<<i) != 0 {
			label = "✓ " + label
		}
		filters = append(filters, makeButton(label, "d", key, v.Toggle(i)))
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]button{
		{step(-1, "‹ #"), makeButton("Сегодня", "d", "today", v.Mask), step(1, "# ›")},
		filters, {makeButton("↻ Обновить", "r", key, v.Mask)},
	}}
}

func decode(data string, now time.Time) (render.View, bool, bool) {
	parts := strings.Split(data, ":")
	if len(parts) != 3 || (parts[0] != "d" && parts[0] != "r") {
		return render.View{}, false, false
	}
	mask, err := strconv.Atoi(parts[2])
	if err != nil || mask < 1 || mask > render.All {
		return render.View{}, false, false
	}
	key := parts[1]
	if key == "today" {
		key = now.Format(time.DateOnly)
	}
	day, err := time.ParseInLocation(time.DateOnly, key, now.Location())
	if err != nil || day.Year() < 1 || day.Year() > 9998 {
		return render.View{}, false, false
	}
	return render.View{Day: day, Mask: mask}, parts[0] == "r", true
}

func (h Handler) allowed(m *models.Message, from int64) bool {
	return h.Owner > 0 && from == h.Owner && m != nil && m.Chat.Type == models.ChatTypePrivate && m.Chat.ID == h.Owner
}

func (h Handler) Handle(ctx context.Context, b *bot.Bot, u *models.Update) {
	now := time.Now().In(config.Minsk)
	v := render.View{Day: now, Mask: render.All}
	messageID := 0
	if q := u.CallbackQuery; q != nil {
		m := q.Message.Message
		if !h.allowed(m, q.From.ID) || m.ID <= 0 {
			return
		}
		view, refresh, ok := decode(q.Data, now)
		answer := &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID}
		if !ok {
			answer.Text = "Откройте расписание через /start"
		} else if refresh {
			answer.Text = "Проверяю расписание…"
		}
		ack, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := b.AnswerCallbackQuery(ack, answer)
		cancel()
		if err != nil {
			slog.Warn("не удалось подтвердить нажатие")
		}
		if !ok {
			return
		}
		v = view
		messageID = m.ID
		if refresh {
			h.Cache.Refresh(ctx)
		}
	} else {
		m := u.Message
		if m == nil || m.From == nil || !h.allowed(m, m.From.ID) {
			return
		}
		fields := strings.Fields(m.Text)
		if len(fields) == 0 || fields[0] != "/start" {
			return
		}
	}
	disabled := true
	preview := &models.LinkPreviewOptions{IsDisabled: &disabled}
	text := render.Text(v, h.Cache.Snapshot(), time.Now().In(config.Minsk))
	keys := keyboard(v)
	request, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var err error
	if messageID == 0 {
		_, err = b.SendMessage(request, &bot.SendMessageParams{ChatID: h.Owner, Text: text, ParseMode: models.ParseModeHTML, ReplyMarkup: keys, LinkPreviewOptions: preview, ProtectContent: true})
	} else {
		_, err = b.EditMessageText(request, &bot.EditMessageTextParams{ChatID: h.Owner, MessageID: messageID, Text: text, ParseMode: models.ParseModeHTML, ReplyMarkup: keys, LinkPreviewOptions: preview})
	}
	if err != nil && !strings.Contains(err.Error(), "message is not modified") {
		slog.Warn("ошибка отправки расписания", "edit", messageID > 0)
	}
}
