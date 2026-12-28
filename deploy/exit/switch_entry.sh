#!/usr/bin/env bash
# Переключает ВХОДНОЙ сервер на новый выходной: заменяет outbound to-exit на созданный install_exit.sh.
#
#   sudo ./switch_entry.sh /root/to-exit.json
#
# Прежний конфиг сохраняется рядом. Новый проверяется до замены, а если интернет через цепочку не пошёл,
# прежний возвращается. Ключи и ссылки пользователей не меняются.
set -euo pipefail

new="${1:?укажите файл to-exit.json с выходного сервера}"
CONF="${XRAY_CONFIG:-/usr/local/etc/xray/config.json}"
LOCK="${XRAY_LOCK:-/run/xray-panel/config.lock}" # тот же замок, что у кабинета: он тоже пишет в этот конфиг
PROBE=socks5h://127.0.0.1:10811 # вход panel-probe, через который кабинет проверяет цепочку
backup="$CONF.bak-exit-$(date +%Y%m%d%H%M%S)"
tmp="${CONF%.json}.newexit.json"

[ "$(id -u)" -eq 0 ] || { echo "Запустите от root" >&2; exit 1; }
trap 'rm -f "$tmp"' EXIT

exec 9>>"$LOCK"
flock -w 20 9 || { echo "Конфиг занят кабинетом, повторите" >&2; exit 1; }
cp -p "$CONF" "$backup"
python3 - "$CONF" "$new" "$tmp" <<'PY'
import json, sys

conf, new = (json.load(open(p)) for p in sys.argv[1:3])
tags = [o.get("tag") for o in conf["outbounds"]]
if new.get("tag") != "to-exit" or tags.count("to-exit") != 1:
    sys.exit("нужен ровно один outbound to-exit и в конфиге, и в файле")
conf["outbounds"][tags.index("to-exit")] = new
with open(sys.argv[3], "w") as f:
    json.dump(conf, f, indent=2, ensure_ascii=False)
PY
chown --reference="$CONF" "$tmp"
chmod --reference="$CONF" "$tmp"
/usr/local/bin/xray run -test -config "$tmp" </dev/null >/dev/null || { echo "Новый конфиг не прошёл проверку" >&2; exit 1; }
mv "$tmp" "$CONF"
systemctl restart xray

for _ in 1 2 3 4 5; do
  sleep 2
  if curl -fs -o /dev/null -m 10 -x "$PROBE" https://www.google.com/generate_204 </dev/null; then
    echo "✓ Цепочка работает, выход: $(curl -s -m 10 -x "$PROBE" https://api.ipify.org </dev/null). Прежний конфиг: $backup"
    exit 0
  fi
done
cp -p "$backup" "$CONF"
systemctl restart xray
echo "✗ Интернет через новый выход не идёт — вернул прежний конфиг" >&2
exit 1
