// File: "osc52_test.go"

package fyneterm

import (
	"encoding/base64"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// osc52Payload кодирует текст так, как его присылает программа (OSC 52).
func osc52Payload(text string) string {
	return base64.StdEncoding.EncodeToString([]byte(text))
}

// newOSC52Engine создаёт движок и виджет с заданной политикой OSC 52.
// Приложение (и его буфер обмена) создаёт вызывающий тест.
func newOSC52Engine(t *testing.T, cfg Config) *vt.Terminal {
	t.Helper()
	engine, err := vt.New(40, 10)
	require.NoError(t, err)
	cfg.Terminal = engine
	cfg.Session = NewPipeSession(40, 10)
	_, err = NewTerminal(cfg)
	require.NoError(t, err)
	return engine
}

// clipboardText читает CLIPBOARD текущего (тестового) приложения.
func clipboardText(t *testing.T) string {
	t.Helper()
	app := fyne.CurrentApp()
	require.NotNil(t, app)
	if app.Clipboard() == nil {
		return ""
	}
	return app.Clipboard().Content()
}

// Test_OSC52_Deny - по умолчанию (deny) запись в буфер игнорируется.
func Test_OSC52_Deny(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	engine := newOSC52Engine(t, Config{})

	app.Clipboard().SetContent("before")
	engine.Callbacks().Clipboard(osc52Payload("from program"))

	require.Equal(t, "before", clipboardText(t))
}

// Test_OSC52_Allow - allow пишет текст в CLIPBOARD.
func Test_OSC52_Allow(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	engine := newOSC52Engine(t, Config{OSC52Policy: "allow"})

	app.Clipboard().SetContent("")
	engine.Callbacks().Clipboard(osc52Payload("pasted text"))

	require.Equal(t, "pasted text", clipboardText(t))
}

// Test_OSC52_Ask - ask вызывает обработчик приложения и сам буфер не меняет.
func Test_OSC52_Ask(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	var got string
	engine := newOSC52Engine(t, Config{
		OSC52Policy: "ask",
		OSC52Ask:    func(text string) { got = text },
	})

	app.Clipboard().SetContent("")
	engine.Callbacks().Clipboard(osc52Payload("secret"))

	require.Equal(t, "secret", got, "обработчик ask получил текст")
	require.Equal(t, "", clipboardText(t), "виджет сам не копирует")
}

// Test_OSC52_LegacyAllow - устаревший AllowOSC52=true читается как allow.
func Test_OSC52_LegacyAllow(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	engine := newOSC52Engine(t, Config{AllowOSC52: true})

	app.Clipboard().SetContent("")
	engine.Callbacks().Clipboard(osc52Payload("legacy"))

	require.Equal(t, "legacy", clipboardText(t))
}

// Test_OSC52_BadBase64 - битый payload не паникует и буфер не меняет.
func Test_OSC52_BadBase64(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	engine := newOSC52Engine(t, Config{OSC52Policy: "allow"})

	app.Clipboard().SetContent("before")
	engine.Callbacks().Clipboard("!!!not-base64!!!")

	require.Equal(t, "before", clipboardText(t))
}
