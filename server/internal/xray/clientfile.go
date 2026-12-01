package xray

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// ClientFormat — формат файла ключа для клиентских приложений.
type ClientFormat string

const (
	FormatXray    ClientFormat = "xray"    // полный конфиг Xray: v2rayN, v2RayTun, Happ
	FormatSingBox ClientFormat = "singbox" // профиль sing-box ≥ 1.11: sing-box, Hiddify, Karing
	FormatClash   ClientFormat = "clash"   // профиль Clash Meta (mihomo): Clash Verge, FlClash, Stash
	FormatText    ClientFormat = "txt"     // ссылки vless:// по одной на строку
)

// ParseClientFormat проверяет формат из запроса.
func ParseClientFormat(raw string) (ClientFormat, bool) {
	switch f := ClientFormat(raw); f {
	case FormatXray, FormatSingBox, FormatClash, FormatText:
		return f, true
	}
	return "", false
}

// ClientFile — готовый к скачиванию файл ключа.
type ClientFile struct {
	Name        string // имя файла с расширением
	ContentType string
	Body        []byte
}

// ClientKey — всё, что нужно для файла одного ключа.
type ClientKey struct {
	Profile   ServerProfile
	Host      string
	PublicKey string
	UUID      string
	Name      string
}

// privateNets — адреса, которые клиент пускает мимо VPN (локальная сеть, loopback).
var privateNets = []string{
	"10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.168.0.0/16",
	"fc00::/7", "fe80::/10", "::1/128",
}

// BuildClientFile собирает файл ключа в нужном формате.
// В sing-box и Clash нет надёжной поддержки XHTTP, поэтому там только TCP и gRPC; в Xray — основной (TCP).
func BuildClientFile(format ClientFormat, key ClientKey) (ClientFile, error) {
	base := fileBaseName(key.Name)
	switch format {
	case FormatText:
		links := BuildLinks(key.Profile, key.Host, key.PublicKey, key.UUID, key.Name)
		uris := make([]string, 0, len(links))
		for _, l := range links {
			uris = append(uris, l.URI)
		}
		body := strings.Join(uris, "\n") + "\n"
		return ClientFile{Name: base + ".txt", ContentType: "text/plain; charset=utf-8", Body: []byte(body)}, nil
	case FormatXray:
		primary, ok := key.transport("tcp")
		if !ok {
			return ClientFile{}, configErr("На сервере нет основного подключения (TCP)")
		}
		body, err := json.MarshalIndent(xrayClientConfig(key, primary), "", "  ")
		if err != nil {
			return ClientFile{}, err
		}
		return ClientFile{Name: base + ".json", ContentType: "application/json", Body: append(body, '\n')}, nil
	case FormatSingBox:
		items := key.transports("tcp", "grpc")
		if len(items) == 0 {
			return ClientFile{}, configErr("На сервере нет подключений TCP и gRPC")
		}
		body, err := json.MarshalIndent(singBoxConfig(key, items), "", "  ")
		if err != nil {
			return ClientFile{}, err
		}
		return ClientFile{Name: base + "-singbox.json", ContentType: "application/json", Body: append(body, '\n')}, nil
	case FormatClash:
		items := key.transports("tcp", "grpc")
		if len(items) == 0 {
			return ClientFile{}, configErr("На сервере нет подключений TCP и gRPC")
		}
		return ClientFile{Name: base + "-clash.yaml", ContentType: "application/yaml; charset=utf-8", Body: []byte(clashConfig(key, items))}, nil
	}
	return ClientFile{}, configErr("Неизвестный формат %q", format)
}

func (k ClientKey) transport(keyName string) (TransportProfile, bool) {
	for _, item := range k.Profile.Transports {
		if item.Transport.Key == keyName {
			return item, true
		}
	}
	return TransportProfile{}, false
}

// transports — виды подключения в порядке keys; отсутствующие на сервере пропускаются.
func (k ClientKey) transports(keys ...string) []TransportProfile {
	var out []TransportProfile
	for _, name := range keys {
		if item, ok := k.transport(name); ok {
			out = append(out, item)
		}
	}
	return out
}

// outboundName — имя подключения в приложении: «Телефон · TCP».
func (k ClientKey) outboundName(item TransportProfile) string {
	return k.Name + " · " + item.Transport.Label
}

// fileBaseName — имя файла из названия ключа: буквы, цифры, «-» и «_»; пустое — «vpn-key».
func fileBaseName(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.TrimSpace(name) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.TrimRight(b.String(), "-")
	if out == "" {
		return "vpn-key"
	}
	return out
}

func xrayClientConfig(key ClientKey, item TransportProfile) map[string]any {
	user := map[string]any{"id": key.UUID, "encryption": "none"}
	if item.Transport.Flow != "" {
		user["flow"] = item.Transport.Flow
	}
	return map[string]any{
		"remarks": key.Name,
		"log":     map[string]any{"loglevel": "warning"},
		"inbounds": []any{
			map[string]any{
				"tag": "socks", "listen": "127.0.0.1", "port": 10808, "protocol": "socks",
				"settings": map[string]any{"udp": true},
				"sniffing": map[string]any{"enabled": true, "destOverride": []string{"http", "tls", "quic"}},
			},
			map[string]any{"tag": "http", "listen": "127.0.0.1", "port": 10809, "protocol": "http"},
		},
		"outbounds": []any{
			map[string]any{
				"tag":      "proxy",
				"protocol": "vless",
				"settings": map[string]any{"vnext": []any{map[string]any{
					"address": key.Host, "port": item.Port, "users": []any{user},
				}}},
				"streamSettings": xrayStream(key, item),
			},
			map[string]any{"tag": "direct", "protocol": "freedom"},
			map[string]any{"tag": "block", "protocol": "blackhole"},
		},
		"routing": map[string]any{
			"domainStrategy": "IPIfNonMatch",
			"rules": []any{
				map[string]any{"type": "field", "ip": privateNets, "outboundTag": "direct"},
			},
		},
	}
}

func xrayStream(key ClientKey, item TransportProfile) map[string]any {
	stream := map[string]any{
		"network":  item.Transport.Network,
		"security": "reality",
		"realitySettings": map[string]any{
			"serverName": key.Profile.SNI, "fingerprint": "chrome", "publicKey": key.PublicKey, "shortId": key.Profile.ShortID,
		},
	}
	if item.GRPCService != nil {
		stream["grpcSettings"] = map[string]any{"serviceName": *item.GRPCService, "multiMode": false}
	}
	if item.XHTTPPath != nil {
		stream["xhttpSettings"] = map[string]any{"path": *item.XHTTPPath, "mode": "auto"}
	}
	return stream
}

func singBoxConfig(key ClientKey, items []TransportProfile) map[string]any {
	names := make([]string, 0, len(items))
	outbounds := []any{}
	for _, item := range items {
		out := map[string]any{
			"type": "vless", "tag": key.outboundName(item),
			"server": key.Host, "server_port": item.Port, "uuid": key.UUID,
			"tls": map[string]any{
				"enabled": true, "server_name": key.Profile.SNI,
				"utls":    map[string]any{"enabled": true, "fingerprint": "chrome"},
				"reality": map[string]any{"enabled": true, "public_key": key.PublicKey, "short_id": key.Profile.ShortID},
			},
		}
		if item.Transport.Flow != "" {
			out["flow"] = item.Transport.Flow
		}
		if item.GRPCService != nil {
			out["transport"] = map[string]any{"type": "grpc", "service_name": *item.GRPCService}
		}
		names = append(names, key.outboundName(item))
		outbounds = append(outbounds, out)
	}
	outbounds = append([]any{
		map[string]any{"type": "selector", "tag": "VPN", "outbounds": names, "default": names[0]},
	}, outbounds...)
	outbounds = append(outbounds, map[string]any{"type": "direct", "tag": "direct"})
	return map[string]any{
		"log": map[string]any{"level": "warn"},
		"inbounds": []any{map[string]any{
			"type": "tun", "tag": "tun-in", "address": []string{"172.19.0.1/30", "fdfe:dcba:9876::1/126"},
			"auto_route": true, "strict_route": true, "stack": "system",
		}},
		"outbounds": outbounds,
		"route": map[string]any{
			"rules": []any{
				map[string]any{"action": "sniff"},
				map[string]any{"protocol": "dns", "action": "hijack-dns"},
				map[string]any{"ip_is_private": true, "outbound": "direct"},
			},
			"final":                 "VPN",
			"auto_detect_interface": true,
		},
	}
}

// yamlString — строка в двойных кавычках: JSON-экранирование подходит и для YAML.
func yamlString(value string) string {
	out, _ := json.Marshal(value)
	return string(out)
}

func clashConfig(key ClientKey, items []TransportProfile) string {
	var b strings.Builder
	b.WriteString("mixed-port: 7890\nallow-lan: false\nmode: rule\nlog-level: warning\nipv6: true\n\nproxies:\n")
	names := make([]string, 0, len(items))
	for _, item := range items {
		name := key.outboundName(item)
		names = append(names, yamlString(name))
		fmt.Fprintf(&b, "  - name: %s\n", yamlString(name))
		b.WriteString("    type: vless\n")
		fmt.Fprintf(&b, "    server: %s\n    port: %d\n    uuid: %s\n", yamlString(key.Host), item.Port, yamlString(key.UUID))
		fmt.Fprintf(&b, "    network: %s\n    udp: true\n    tls: true\n", item.Transport.Network)
		if item.Transport.Flow != "" {
			fmt.Fprintf(&b, "    flow: %s\n", item.Transport.Flow)
		}
		fmt.Fprintf(&b, "    servername: %s\n    client-fingerprint: chrome\n", yamlString(key.Profile.SNI))
		fmt.Fprintf(&b, "    reality-opts:\n      public-key: %s\n      short-id: %s\n",
			yamlString(key.PublicKey), yamlString(key.Profile.ShortID))
		if item.GRPCService != nil {
			fmt.Fprintf(&b, "    grpc-opts:\n      grpc-service-name: %s\n", yamlString(*item.GRPCService))
		}
	}
	fmt.Fprintf(&b, "\nproxy-groups:\n  - name: VPN\n    type: select\n    proxies: [%s]\n\nrules:\n", strings.Join(names, ", "))
	for _, cidr := range privateNets {
		rule := "IP-CIDR"
		if strings.Contains(cidr, ":") {
			rule = "IP-CIDR6"
		}
		fmt.Fprintf(&b, "  - %s,%s,DIRECT,no-resolve\n", rule, cidr)
	}
	b.WriteString("  - MATCH,VPN\n")
	return b.String()
}
