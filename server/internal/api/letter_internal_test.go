package api

import (
	"strings"
	"testing"
)

func TestRenderLetter(t *testing.T) {
	base := letterData{
		Subject: "Новый пароль",
		Site:    "kemsekov",
		Intro:   "Кто-то попросил сменить пароль.",
		Button:  "Задать новый пароль",
		Link:    "https://panel.example.com/reset-password?token=abc_DEF-123",
		Outro:   "Ссылка действует 1 час.",
	}
	tests := []struct {
		name    string
		data    letterData
		want    []string
		notWant []string
	}{
		{
			name: "тёмная схема по умолчанию",
			data: base,
			want: []string{
				`<meta name="color-scheme" content="dark">`,
				`<meta name="supported-color-schemes" content="dark">`,
				`bgcolor="#04100d"`,
			},
		},
		{
			name: "стекло: полупрозрачная карточка, рамка и цветные пятна",
			data: base,
			want: []string{"rgba(20,29,25,0.72)", "border-radius:28px", "radial-gradient("},
		},
		{
			name: "кнопка и запасная ссылка ведут по адресу из письма",
			data: base,
			want: []string{
				`<a href="https://panel.example.com/reset-password?token=abc_DEF-123" style="display:inline-block`,
				">Задать новый пароль</a>",
				">https://panel.example.com/reset-password?token=abc_DEF-123</a>",
			},
		},
		{
			name: "тексты и подпись",
			data: base,
			want: []string{"<title>Новый пароль</title>", ">kemsekov</td>", "Кто-то попросил сменить пароль.", "Ссылка действует 1 час."},
			// имя сервиса уже в шапке — подписи внизу нет
			notWant: []string{"— kemsekov"},
		},
		{
			name: "логотип вложен в письмо",
			data: base,
			want: []string{`src="cid:logo"`},
		},
		{
			name:    "HTML в тексте экранируется",
			data:    letterData{Site: `<b>x</b>`, Intro: `<script>alert(1)</script>`, Button: "Войти", Link: "https://panel.example.com/", Outro: `"кавычки" & амперсанд`},
			want:    []string{"&lt;b&gt;x&lt;/b&gt;", "&lt;script&gt;alert(1)&lt;/script&gt;", "&#34;кавычки&#34; &amp; амперсанд"},
			notWant: []string{"<script>", "<b>x</b>"},
		},
		{
			name:    "небезопасная ссылка не попадает в href",
			data:    letterData{Site: "s", Button: "Войти", Link: "javascript:alert(1)"},
			want:    []string{`href="#ZgotmplZ"`},
			notWant: []string{`href="javascript:`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := renderLetter(tt.data)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range tt.want {
				if !strings.Contains(got, s) {
					t.Errorf("нет %q", s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(got, s) {
					t.Errorf("лишнее %q", s)
				}
			}
		})
	}
}
