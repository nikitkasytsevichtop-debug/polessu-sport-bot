package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-telegram/bot"
	"polessu-sport-bot/internal/cache"
	"polessu-sport-bot/internal/config"
	"polessu-sport-bot/internal/parser"
	"polessu-sport-bot/internal/render"
	"polessu-sport-bot/internal/telegram"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
func run() error {
	check := flag.Bool("check", false, "проверить сайт без Telegram")
	dir := flag.String("cache", "cache", "каталог расписаний")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store, err := cache.Open(*dir, parser.Fetch)
	if err != nil {
		return err
	}
	if *check {
		store.Refresh(ctx)
		now := time.Now().In(config.Minsk)
		data := store.Snapshot()
		fmt.Println(render.Text(render.View{Day: now, Mask: render.All}, data, now))
		for _, r := range data {
			if r.Stale || r.Updated.IsZero() {
				return errors.New("не все источники доступны")
			}
		}
		return nil
	}
	token, owner, err := config.Credentials()
	if err != nil {
		return err
	}
	handler := telegram.Handler{Owner: owner, Cache: store}
	b, err := bot.New(token, bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "callback_query"}), bot.WithWorkers(1), bot.WithNotAsyncHandlers(), bot.WithDefaultHandler(handler.Handle), bot.WithCheckInitTimeout(10*time.Second), bot.WithErrorsHandler(func(error) { slog.Warn("ошибка Telegram API") }))
	if err != nil {
		return errors.New("проверьте BOT_TOKEN и доступ к Telegram")
	}
	store.Refresh(ctx)
	go store.Run(ctx)
	slog.Info("бот запущен")
	b.Start(ctx)
	return nil
}
