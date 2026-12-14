#!/bin/bash
set -euo pipefail
umask 077
cd -- "$(dirname -- "$0")"
arch=$(dpkg --print-architecture)
case "$arch" in
  amd64|arm64) ;;
  *) echo "Архитектура $arch не поддерживается" >&2; exit 1 ;;
esac
sha256sum --check SHA256SUMS
if [[ ${1:-} == --check ]]; then
  temp=$(mktemp -d)
  trap 'rm -rf -- "$temp"' EXIT
  "./bot-$arch" -check -cache "$temp"
  exit
fi
if (( EUID != 0 )); then echo 'Запустите установщик от root' >&2; exit 1; fi
if [[ ! -d /run/systemd/system || ! -s /etc/ssl/certs/ca-certificates.crt ]]; then
  echo 'Нужны systemd и пакет ca-certificates' >&2; exit 1
fi
config=/etc/polessu-bot/bot.env
bin=/opt/polessu-bot/bot
unit=/etc/systemd/system/polessu-bot.service
if [[ ! -e $config && ( -e $bin || -e $unit ) ]]; then
  echo 'Обнаружена другая установка polessu-bot. Проверьте пути.' >&2; exit 1
fi
install -d -m 0700 /etc/polessu-bot
if [[ ! -s $config || ${1:-} == --configure ]]; then
  read -rp 'Ваш числовой Telegram ID: ' owner
  [[ $owner =~ ^[1-9][0-9]{0,15}$ ]] || { echo 'Неверный ID' >&2; exit 1; }
  read -rsp 'Токен нового бота от @BotFather (ввод скрыт): ' token
  echo
  [[ $token =~ ^[0-9]+:[a-zA-Z0-9_-]{20,}$ ]] || { echo 'Неверный формат токена' >&2; exit 1; }
  printf 'BOT_TOKEN=%s\nOWNER_ID=%s\n' "$token" "$owner" > "$config.new"
  unset token
  chmod 600 "$config.new"
  mv -f "$config.new" "$config"
fi
install -d -m 0755 /opt/polessu-bot
install -m 0755 "bot-$arch" "$bin.new"
mv -f "$bin.new" "$bin"
install -m 0644 polessu-bot.service "$unit"
systemctl daemon-reload
systemctl enable polessu-bot.service
systemctl restart polessu-bot.service
echo 'Служба запущена. Проверьте журнал и отправьте /start новому боту.'
echo 'journalctl -u polessu-bot -n 20 --no-pager'
