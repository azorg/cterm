// File: "tabs_test.go"

package fynelayout

import (
	"sync"
	"testing"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2/test"
)

// demoSession - сеанс для демо/тестов: Wait блокируется до Close, иначе
// вкладка закрывается сразу после создания.
type demoSession struct {
	*fyneterm.PipeSession
	done chan struct{}
	once sync.Once
}

func newDemoSession(cols, rows int) *demoSession {
	return &demoSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
		done: make(chan struct{})}
}

func (s *demoSession) Wait() error { <-s.done; return nil }
func (s *demoSession) Close() error {
	s.once.Do(func() { close(s.done) })
	return s.PipeSession.Close()
}

func widgetConfig(term *vt.Terminal) fyneterm.Config {
	return fyneterm.Config{Terminal: term, Scrollback: 100}
}

// Test_TabActions_WithTabs - общие действия работают на реальном
// fyneterm.Tabs: это P0-демо «ctty на общем коде» (без SSH).
func Test_TabActions_WithTabs(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(c, r int) (fyneterm.Session, error) {
			return newDemoSession(c, r), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})

	reg := fyneterm.NewRegistry()
	for _, a := range TabActions(DefaultBindings()) {
		id := fyneterm.ActionID(a.ID)
		b, _ := fyneterm.ParseBindings(a.Defaults)
		reg.Add(&fyneterm.Action{
			ID: id, Label: a.Label, Category: fyneterm.CategoryTab,
			Defaults: b, Bindings: b,
			Handler: func() {
				if h := TabHandler(id); h != nil {
					h(tabs)
				}
			},
			Enabled: func() bool { return TabEnabled(tabs, id) },
		})
	}
	require.True(t, reg.Invoke(ActionTabNew))
	require.True(t, reg.Invoke(ActionTabNew))
	require.Equal(t, 2, tabs.Count())
	require.True(t, reg.Invoke("tab-select-1"))
	require.Equal(t, 0, tabs.ActiveIndex())
	require.True(t, reg.Invoke(ActionTabLast))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.True(t, reg.Invoke(ActionTabMoveLeft))
	require.Equal(t, 0, tabs.ActiveIndex())
}

// Test_TileActions_WithTiles - общие действия раскладки на реальном
// fyneterm.Tiles: сплит, зум, 2x2/каталог (P0-демо).
func Test_TileActions_WithTiles(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles, err := fyneterm.NewTiles(fyneterm.TilesConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(c, r int) (fyneterm.Session, error) {
			return newDemoSession(c, r), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tiles.Count() > 0 {
			if err := tiles.ClosePane(tiles.ActiveID()); err != nil {
				break
			}
		}
	})
	_, err = tiles.NewPane(fyneterm.SplitH)
	require.NoError(t, err)
	_, err = tiles.NewPane(fyneterm.SplitV)
	require.NoError(t, err)

	mode := ModeTiles
	var toggled int
	reg := fyneterm.NewRegistry()
	for _, a := range LayoutActions(DefaultBindings()) {
		id := fyneterm.ActionID(a.ID)
		b, _ := fyneterm.ParseBindings(a.Defaults)
		reg.Add(&fyneterm.Action{
			ID: id, Label: a.Label, Category: fyneterm.CategoryLayout,
			Defaults: b, Bindings: b,
			Handler: TileHandler(id, TileCallbacks{
				GetTiles:     func() *fyneterm.Tiles { return tiles },
				Mode:         func() string { return mode },
				Toggle:       func() error { toggled++; return nil },
				EnsureTiles:  func() *fyneterm.Tiles { return tiles },
				ResizeWindow: func(int, int) bool { return true },
			}),
			Enabled: func() bool { return TileEnabled(id, tiles, mode) },
		})
	}
	require.True(t, reg.Invoke(ActionLayoutSplitH))
	require.Equal(t, 3, tiles.Count())
	require.True(t, reg.Invoke(ActionLayoutSplitV))
	require.Equal(t, 4, tiles.Count())
	require.True(t, reg.Invoke(ActionLayoutZoom))
	require.True(t, tiles.Zoomed() != "")
	require.True(t, reg.Invoke(ActionLayoutZoom))
	require.True(t, tiles.Zoomed() == "", "zoom должен сниматься тем же действием")
	require.True(t, reg.Invoke(ActionLayoutTile))
	require.Equal(t, 1, toggled)
}

// EOF: "tabs_test.go"
