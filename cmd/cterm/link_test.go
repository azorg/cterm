// File: "link_test.go"

//go:build gui

package main

import (
	"strings"
	"testing"

	"github.com/azorg/xlog"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_AllowedLinkScheme - SPEC S4: разрешены только http/https/file
// (регистр не важен); прочие схемы и относительные адреса отвергаются.
func Test_AllowedLinkScheme(t *testing.T) {
	allow := []string{
		"http://example.com",
		"https://example.com/path?q=1#frag",
		"HTTPS://EXAMPLE.COM",
		"file:///etc/hosts",
	}
	for _, link := range allow {
		require.True(t, allowedLinkScheme(link), "должна разрешаться: %q", link)
	}

	deny := []string{
		"javascript:alert(1)",
		"data:text/html;base64,AAAA",
		"mailto:user@example.com",
		"ftp://example.com/file",
		"tel:+1234567890",
		"example.com/no-scheme",
		"",
		"   ",
	}
	for _, link := range deny {
		require.False(t, allowedLinkScheme(link), "должна отвергаться: %q", link)
	}
}

// Test_ShortLink - длинный адрес обрезается для диалога/журнала.
func Test_ShortLink(t *testing.T) {
	short := "https://example.com/ok"
	require.Equal(t, short, shortLink(short))

	long := "https://example.com/" + strings.Repeat("x", maxLinkLen)
	got := shortLink(long)
	require.Equal(t, maxLinkLen+3, len(got))
	require.True(t, strings.HasSuffix(got, "..."))
}

// Test_LinkClicker - обработчик возвращает false без ссылки и true при
// клике по ссылке (недопустимая схема не открывается).
func Test_LinkClicker(t *testing.T) {
	log := xlog.NewNop()

	none := linkClicker(func(int, int) string { return "" }, nil, log)
	require.False(t, none(1, 1))

	bad := linkClicker(
		func(int, int) string { return "javascript:alert(1)" }, nil, log)
	require.True(t, bad(1, 1), "клик по ссылке обработан (отвергнут)")

	nilAt := linkClicker(nil, nil, log)
	require.False(t, nilAt(1, 1))
}
