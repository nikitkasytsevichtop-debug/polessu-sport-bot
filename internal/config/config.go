package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

var Minsk = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Minsk")
	if err != nil {
		panic(err)
	}
	return loc
}()

func Credentials() (string, int64, error) {
	token := strings.TrimSpace(os.Getenv("BOT_TOKEN"))
	id, err := strconv.ParseInt(os.Getenv("OWNER_ID"), 10, 64)
	if err != nil || id <= 0 || !strings.Contains(token, ":") {
		return "", 0, errors.New("задайте BOT_TOKEN и положительный OWNER_ID")
	}
	return token, id, nil
}
