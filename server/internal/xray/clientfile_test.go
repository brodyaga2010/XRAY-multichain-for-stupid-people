package xray

import (
	"encoding/json"
	"strings"
	"testing"
)

func testClientKey(t *testing.T, name string) ClientKey {
	t.Helper()
	profile, err := BuildServerProfile(DryRunConfig())
	if err != nil {
		t.Fatal(err)
	}
	return ClientKey{Profile: profile, Host: "vpn.example.com", PublicKey: "PUB", UUID: uuidA, Name: name}
}

// dig достаёт значение по пути из ключей объектов и индексов массивов.
func dig(t *testing.T, v any, path ...any) any {
	t.Helper()
	for _, step := range path {
		switch s := step.(type) {
		case string:
			v = v.(map[string]any)[s]
		case int:
			v = v.([]any)[s]
		}
	}
	return v
}

func TestParseClientFormat(t *testing.T) {
	tests := []struct {
		raw    string
		want   ClientFormat
		wantOK bool
	}{
		{"xray", FormatXray, true},
		{"singbox", FormatSingBox, true},
		{"clash", FormatClash, true},
		{"txt", FormatText, true},
		{"", "", false},
		{"yaml", "", false},
		{"XRAY", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, ok := ParseClientFormat(tt.raw)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ParseClientFormat(%q) = %q, %v", tt.raw, got, ok)
			}
		})
	}
}

func TestFileBaseName(t *testing.T) {
	tests := []struct{ name, want string }{
		{"Мой телефон", "Мой-телефон"},
		{"  Tv  ", "Tv"},
		{"mama Kati / iPad!", "mama-Kati-iPad"},
		{"ноут_2", "ноут_2"},
		{"https://panel.example.com/sub/abc", "https-panel-example-com-sub-abc"},
		{"", "vpn-key"},
		{"***", "vpn-key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fileBaseName(tt.name); got != tt.want {
				t.Errorf("fileBaseName(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestBuildClientFileNamesAndTypes(t *testing.T) {
	key := testClientKey(t, "Мой телефон")
	tests := []struct {
		format   ClientFormat
		wantName string
		wantType string
	}{
		{FormatXray, "Мой-телефон.json", "application/json"},
		{FormatSingBox, "Мой-телефон-singbox.json", "application/json"},
		{FormatClash, "Мой-телефон-clash.yaml", "application/yaml; charset=utf-8"},
		{FormatText, "Мой-телефон.txt", "text/plain; charset=utf-8"},
	}
	for _, tt := range tests {
		t.Run(string(tt.format), func(t *testing.T) {
			file, err := BuildClientFile(tt.format, key)
			if err != nil {
				t.Fatal(err)
			}
			if file.Name != tt.wantName || file.ContentType != tt.wantType || len(file.Body) == 0 {
				t.Errorf("файл %q (%s), %d байт", file.Name, file.ContentType, len(file.Body))
			}
			if !strings.HasSuffix(string(file.Body), "\n") {
				t.Error("файл должен заканчиваться переводом строки")
			}
		})
	}

	t.Run("неизвестный формат", func(t *testing.T) {
		if _, err := BuildClientFile("zip", key); err == nil {
			t.Error("ждали ошибку")
		}
	})
}

func TestBuildClientFileXray(t *testing.T) {
	file, err := BuildClientFile(FormatXray, testClientKey(t, "Tv"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg any
	if err := json.Unmarshal(file.Body, &cfg); err != nil {
		t.Fatalf("невалидный JSON: %v", err)
	}
	tests := []struct {
		name string
		path []any
		want any
	}{
		{"название", []any{"remarks"}, "Tv"},
		{"протокол", []any{"outbounds", 0, "protocol"}, "vless"},
		{"адрес", []any{"outbounds", 0, "settings", "vnext", 0, "address"}, "vpn.example.com"},
		{"порт основного", []any{"outbounds", 0, "settings", "vnext", 0, "port"}, float64(443)},
		{"uuid", []any{"outbounds", 0, "settings", "vnext", 0, "users", 0, "id"}, uuidA},
		{"flow", []any{"outbounds", 0, "settings", "vnext", 0, "users", 0, "flow"}, "xtls-rprx-vision"},
		{"сеть", []any{"outbounds", 0, "streamSettings", "network"}, "tcp"},
		{"reality sni", []any{"outbounds", 0, "streamSettings", "realitySettings", "serverName"}, "vpn.example.com"},
		{"reality pbk", []any{"outbounds", 0, "streamSettings", "realitySettings", "publicKey"}, "PUB"},
		{"reality sid", []any{"outbounds", 0, "streamSettings", "realitySettings", "shortId"}, "dryrun01"},
		{"локальная сеть мимо VPN", []any{"routing", "rules", 0, "outboundTag"}, "direct"},
		{"socks на localhost", []any{"inbounds", 0, "listen"}, "127.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dig(t, cfg, tt.path...); got != tt.want {
				t.Errorf("%v = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestBuildClientFileSingBox(t *testing.T) {
	file, err := BuildClientFile(FormatSingBox, testClientKey(t, "Tv"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg any
	if err := json.Unmarshal(file.Body, &cfg); err != nil {
		t.Fatalf("невалидный JSON: %v", err)
	}
	outbounds := dig(t, cfg, "outbounds").([]any)
	if len(outbounds) != 4 { // selector, TCP, gRPC, direct — без XHTTP
		t.Fatalf("outbounds: %d", len(outbounds))
	}
	tests := []struct {
		name string
		path []any
		want any
	}{
		{"выбор подключения", []any{"outbounds", 0, "type"}, "selector"},
		{"по умолчанию TCP", []any{"outbounds", 0, "default"}, "Tv · TCP"},
		{"TCP", []any{"outbounds", 1, "tag"}, "Tv · TCP"},
		{"TCP flow", []any{"outbounds", 1, "flow"}, "xtls-rprx-vision"},
		{"TCP порт", []any{"outbounds", 1, "server_port"}, float64(443)},
		{"reality", []any{"outbounds", 1, "tls", "reality", "public_key"}, "PUB"},
		{"utls", []any{"outbounds", 1, "tls", "utls", "fingerprint"}, "chrome"},
		{"gRPC", []any{"outbounds", 2, "tag"}, "Tv · gRPC"},
		{"gRPC порт", []any{"outbounds", 2, "server_port"}, float64(8443)},
		{"gRPC сервис", []any{"outbounds", 2, "transport", "service_name"}, "xray_grpc_service"},
		{"gRPC без flow", []any{"outbounds", 2, "flow"}, nil},
		{"весь трафик в VPN", []any{"route", "final"}, "VPN"},
		{"tun", []any{"inbounds", 0, "type"}, "tun"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dig(t, cfg, tt.path...); got != tt.want {
				t.Errorf("%v = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestBuildClientFileClash(t *testing.T) {
	file, err := BuildClientFile(FormatClash, testClientKey(t, `Tv "зал"`))
	if err != nil {
		t.Fatal(err)
	}
	body := string(file.Body)
	tests := []struct {
		name string
		want string
	}{
		{"имя с кавычками экранировано", `- name: "Tv \"зал\" · TCP"`},
		{"gRPC", `- name: "Tv \"зал\" · gRPC"`},
		{"порт TCP", "port: 443\n"},
		{"порт gRPC", "port: 8443\n"},
		{"flow", "flow: xtls-rprx-vision\n"},
		{"reality", "public-key: \"PUB\"\n      short-id: \"dryrun01\"\n"},
		{"сервис gRPC", "grpc-service-name: \"xray_grpc_service\"\n"},
		{"группа", "proxies: [\"Tv \\\"зал\\\" · TCP\", \"Tv \\\"зал\\\" · gRPC\"]\n"},
		{"локальная сеть мимо VPN", "- IP-CIDR,192.168.0.0/16,DIRECT,no-resolve\n"},
		{"IPv6", "- IP-CIDR6,fc00::/7,DIRECT,no-resolve\n"},
		{"остальное в VPN", "- MATCH,VPN\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(body, tt.want) {
				t.Errorf("нет %q в\n%s", tt.want, body)
			}
		})
	}
	if strings.Contains(body, "xhttp") {
		t.Error("XHTTP в Clash не поддерживается — его не должно быть")
	}
}

func TestBuildClientFileText(t *testing.T) {
	key := testClientKey(t, "Tv")
	file, err := BuildClientFile(FormatText, key)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(file.Body)), "\n")
	links := BuildLinks(key.Profile, key.Host, key.PublicKey, key.UUID, key.Name)
	if len(lines) != len(links) {
		t.Fatalf("строк %d, ссылок %d", len(lines), len(links))
	}
	for i, link := range links {
		if lines[i] != link.URI {
			t.Errorf("строка %d: %s", i, lines[i])
		}
	}
}

func TestBuildClientFileWithoutTransports(t *testing.T) {
	key := testClientKey(t, "Tv")
	key.Profile.Transports = []TransportProfile{{Transport: Transports[2], Port: 2053}} // только XHTTP
	tests := []struct {
		format  ClientFormat
		wantErr bool
	}{
		{FormatXray, true},
		{FormatSingBox, true},
		{FormatClash, true},
		{FormatText, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.format), func(t *testing.T) {
			_, err := BuildClientFile(tt.format, key)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v", err)
			}
		})
	}
}
