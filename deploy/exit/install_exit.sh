#!/usr/bin/env bash
# Настраивает ВЫХОДНОЙ сервер цепочки (Ubuntu/Debian, amd64): Xray с одним входом VLESS + REALITY + Vision.
#
#   sudo ./install_exit.sh --entry-ip 203.0.113.10 [--address 198.51.100.20] [--sni www.samsung.com]
#
# Нужен /usr/local/bin/xray — удобнее всего скопировать с входного сервера, чтобы версии совпадали.
# UUID и ключи REALITY создаются здесь же. Готовый outbound для входа ложится в /root/to-exit.json (секрет!):
# перенесите его на входной сервер и выполните там switch_entry.sh.
# Повторный запуск не меняет существующий конфиг и ключи.
#
# --sni: сайт для маскировки. Нужны TLS 1.3 и HTTP/2, близко к серверу и лучше без IPv6-адресов: REALITY
# обращается к нему при каждом подключении, и сломанный IPv6 добавил бы задержку.
set -euo pipefail

entry_ip="" address="" sni="www.samsung.com"
while [ $# -gt 0 ]; do
  case "$1" in
    --entry-ip) entry_ip="$2"; shift 2 ;;
    --address) address="$2"; shift 2 ;;
    --sni) sni="$2"; shift 2 ;;
    *) echo "Неизвестный параметр: $1" >&2; exit 2 ;;
  esac
done

XRAY="${XRAY_BINARY:-/usr/local/bin/xray}"
CONF_DIR="${XRAY_CONF_DIR:-/usr/local/etc/xray}"
OUT="${TO_EXIT_FILE:-/root/to-exit.json}"
CONF="$CONF_DIR/config.json"

[ "$(id -u)" -eq 0 ] || { echo "Запустите от root" >&2; exit 1; }
[ -n "$entry_ip" ] || { echo "Нужен --entry-ip — IPv4 входного сервера" >&2; exit 2; }
[ -x "$XRAY" ] || { echo "Нет $XRAY — скопируйте его с входного сервера" >&2; exit 1; }
[ -n "$address" ] || address="$(ip -4 route get 1.1.1.1 | grep -oP 'src \K\S+')"

id xray >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin xray
install -d -m 750 -o root -g xray "$CONF_DIR"

if [ -e "$CONF" ]; then
  echo "Конфиг $CONF уже есть — ключи не меняю"
else
  (
    umask 077
    python3 - "$XRAY" "$CONF" "$OUT" "$address" "$sni" <<'PY'
import json, re, secrets, subprocess, sys, uuid

xray, conf, out, address, sni = sys.argv[1:]
keys = subprocess.run([xray, "x25519"], capture_output=True, text=True, stdin=subprocess.DEVNULL, check=True).stdout
private = re.search(r"(?im)^private\s*key:\s*(\S+)", keys).group(1)
public = re.search(r"(?im)^(?:password|public)[^:]*:\s*(\S+)", keys).group(1)
user, short_id, flow = str(uuid.uuid4()), secrets.token_hex(8), "xtls-rprx-vision"

# Внутренние адреса закрыты: через VPN нельзя попасть в сеть провайдера и к службам самого сервера.
internal = ["0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
            "192.168.0.0/16", "::1/128", "fc00::/7", "fe80::/10"]
server = {
    "log": {"loglevel": "warning"},
    "inbounds": [{
        "tag": "from-entry", "listen": "0.0.0.0", "port": 443, "protocol": "vless",
        "settings": {"clients": [{"id": user, "flow": flow, "email": "entry"}], "decryption": "none"},
        "streamSettings": {"network": "tcp", "security": "reality", "realitySettings": {
            "show": False, "dest": f"{sni}:443", "xver": 0, "serverNames": [sni],
            "privateKey": private, "shortIds": [short_id]}},
    }],
    "outbounds": [
        {"tag": "direct", "protocol": "freedom", "streamSettings": {"sockopt": {"domainStrategy": "UseIPv4"}}},
        {"tag": "block", "protocol": "blackhole"},
    ],
    "routing": {"rules": [{"type": "field", "outboundTag": "block", "ip": internal}]},
}
to_exit = {
    "tag": "to-exit", "protocol": "vless",
    "settings": {"vnext": [{"address": address, "port": 443,
                            "users": [{"id": user, "encryption": "none", "flow": flow}]}]},
    "streamSettings": {"network": "tcp", "security": "reality", "realitySettings": {
        "fingerprint": "chrome", "publicKey": public, "serverName": sni, "shortId": short_id}},
}
for path, data in ((out, to_exit), (conf, server)):
    with open(path, "w") as f:
        json.dump(data, f, indent=2)
PY
  )
  echo "Outbound для входного сервера: $OUT"
fi
chown root:xray "$CONF"
chmod 640 "$CONF"
"$XRAY" run -test -config "$CONF" </dev/null >/dev/null || { echo "Конфиг не прошёл проверку Xray" >&2; exit 1; }

# Проверка генерации без установки службы (для тестов).
[ "${CONFIG_ONLY:-}" = 1 ] && exit 0

cat >/etc/systemd/system/xray.service <<'UNIT'
[Unit]
Description=Xray (выходной сервер VPN)
After=network-online.target nss-lookup.target
Wants=network-online.target

[Service]
User=xray
Group=xray
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
AmbientCapabilities=CAP_NET_BIND_SERVICE
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ExecStart=/usr/local/bin/xray run -config /usr/local/etc/xray/config.json
Restart=on-failure
RestartSec=3
LimitNOFILE=1000000

[Install]
WantedBy=multi-user.target
UNIT

modprobe tcp_bbr
echo tcp_bbr >/etc/modules-load.d/bbr.conf
echo 'net.ipv4.tcp_congestion_control = bbr' >/etc/sysctl.d/99-xray-exit.conf
sysctl -q -p /etc/sysctl.d/99-xray-exit.conf

# Порт VPN открыт только входному серверу. Сам ufw не включаем: без правила для SSH можно потерять доступ.
if command -v ufw >/dev/null && ufw status | grep -q '^Status: active'; then
  ufw allow proto tcp from "$entry_ip" to any port 443 comment 'VPN entry' >/dev/null
else
  echo "ufw выключен: порт 443 открыт всем"
fi

systemctl daemon-reload
systemctl enable --now xray
sleep 2
systemctl is-active --quiet xray || { journalctl -u xray -n 20 --no-pager >&2; exit 1; }
echo "✓ Выходной сервер готов: $address:443"
