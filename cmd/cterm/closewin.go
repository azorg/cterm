// File: "closewin.go"

//go:build gui

/*
Закрытие окна и потеря окна (SPEC U3 п.8, баг 0021).

Инцидент 2026.12.04: Автор закрыл окна cterm и потерял три сессии pi.
Причины - две, и обе в этой части приложения:

 1. CloseIntercept (кнопка X, alt+F4, «Закрыть» оконного менеджера) сразу
    закрывал сеансы всех вкладок: подтверждения для ОКНА не было вовсе
    (для одиночной вкладки оно есть - tabs.confirm-close).

 2. Если окно уничтожено ИЗВНЕ (xkill, падение/перезапуск WM,
    XDestroyWindow), Fyne/GLFW не вызывают ни CloseIntercept, ни
    OnClosed: приложение продолжает жить без окна с живыми сессиями, а
    затем падает в C - сначала отрисовка по уничтоженному окну, а при
    завершении последней сессии - двойное glfwDestroyWindow и SIGABRT
    (recover невозможен). Поэтому потерю окна отслеживаем сами и
    завершаемся штатно: сохранить состояние, закрыть сеансы, выйти, не
    трогая ни Fyne, ни GLFW.

Проверки: closewin_test.go (подтверждение, его отсутствие, потеря окна).
*/

package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/xlog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// windowLostPoll - как часто проверять, что окно ещё на дисплее.
//
// 50 мс - не «как можно чаще», а требование устойчивости: после внешнего
// разрушения окна ЛЮБАЯ отрисовка (мигание курсора - раз в 530 мс)
// падает в C, поэтому окно надо заметить раньше следующего кадра.
// Опрос - два X-запроса (дерево окон и геометрия), они дешевле кадра.
const windowLostPoll = 50 * time.Millisecond

// windowLostMisses - сколько подряд неудачных проверок означают «окно
// уничтожено». Одиночный сбой не считается: при смене режима окна WM
// успевает пересоздать атрибуты, а запрос _NET_WM_PID отвечает не сразу.
const windowLostMisses = 3

// windowGoneExitWait - сколько ждать самостоятельного выхода сеансов
// после SIGHUP, прежде чем завершить процесс при потере окна. Больше
// ptyKillGrace (2 с) из pkg/fyneterm: за это время сеансы, вышедшие по
// SIGHUP, успевают сохранить состояние, а упрямые получают SIGKILL.
const windowGoneExitWait = 3 * time.Second

// windowCloser - реакция приложения на закрытие окна (SPEC U3 п.8).
//
// Поля - функции, а не ссылки на объекты Fyne: обработчик проверяется
// тестами без настоящего окна и без GLFW (closewin_test.go).
type windowCloser struct {
	// Running - сколько сеансов в окне ещё работает (Tabs.Running +
	// Tiles.Running).
	Running func() int
	// ConfirmOn - спрашивать ли подтверждение (window.confirm-close).
	ConfirmOn func() bool
	// Confirm показывает диалог; yes - пользователь согласился, no -
	// отказался (диалог закрыт).
	Confirm func(n int, yes, no func())
	// Save сохраняет состояние окна и клавиатуры (SPEC C8).
	Save func()
	// Shutdown закрывает сеансы всех контейнеров окна.
	Shutdown func()
	// Close закрывает окно средствами Fyne.
	Close func()
	// Wait ждёт завершения сеансов не дольше срока (путь потери окна).
	Wait func(timeout time.Duration)
	// Log - журнал приложения.
	Log *xlog.Logger

	closed    atomic.Bool // окно закрывается/закрыто
	prompting atomic.Bool // диалог подтверждения на экране
	lost      atomic.Bool // окно уничтожено извне (баг 0021)
}

// CloseRequested - обработчик CloseIntercept (SPEC U3 п.8).
//
// При работающих сеансах и включённом window.confirm-close сначала
// спрашивает: закрытие окна убивает ВСЕ вкладки и плитки сразу, и вопрос -
// единственная защита от случайного alt+F4. Повторное нажатие при уже
// открытом диалоге игнорируется (второй диалог не нужен).
func (c *windowCloser) CloseRequested() {
	if c == nil || c.closed.Load() {
		return
	}
	if c.ConfirmOn != nil && c.ConfirmOn() && c.Running != nil {
		if n := c.Running(); n > 0 {
			if c.prompting.Swap(true) {
				return
			}
			if c.Log != nil {
				c.Log.Info("window close requested, asking confirmation",
					"sessions", n)
			}
			c.Confirm(n, func() {
				c.prompting.Store(false)
				c.finish()
			}, func() {
				c.prompting.Store(false)
				if c.Log != nil {
					c.Log.Info("window close cancelled")
				}
			})
			return
		}
	}
	c.finish()
}

// Empty - последняя сессия окна завершилась (OnEmpty контейнеров).
//
// hold - не закрывать окно (terminal.hold): сеансы всё равно закрываются,
// состояние сохраняется. Если окно уже потеряно или закрывается, обработчик
// ничего не делает: второй Close по уничтоженному окну - это SIGABRT
// (баг 0021).
func (c *windowCloser) Empty(hold bool) {
	if c == nil || c.closed.Load() {
		return
	}
	if hold {
		if c.closed.Swap(true) {
			return
		}
		c.saveAndShutdown()
		return
	}
	c.finish()
}

// MarkClosed помечает окно закрытым: дальнейшие CloseRequested/Empty
// ничего не делают (OnClosed, выход по сигналу).
func (c *windowCloser) MarkClosed() bool {
	if c == nil {
		return false
	}
	return !c.closed.Swap(true)
}

// MarkLost отмечает потерю окна (уничтожено извне). Возвращает true,
// если это первая отметка: наблюдатель выполняет уборку один раз.
func (c *windowCloser) MarkLost() bool {
	if c == nil || c.closed.Load() || c.lost.Swap(true) {
		return false
	}
	c.closed.Store(true)
	return true
}

// WindowLost сообщает, что окна на дисплее больше нет.
func (c *windowCloser) WindowLost() bool {
	return c != nil && c.lost.Load()
}

// SaveAndShutdown сохраняет состояние и закрывает сеансы, НЕ трогая
// окно: путь потери окна (окна уже нет, любой Close - падение в C).
func (c *windowCloser) SaveAndShutdown() { c.saveAndShutdown() }

// finish закрывает окно: состояние и сеансы, затем Close.
func (c *windowCloser) finish() {
	if c == nil || c.closed.Swap(true) {
		return
	}
	c.saveAndShutdown()
	if c.Close != nil {
		c.Close()
	}
}

// saveAndShutdown - общая часть finish и пути потери окна.
//
// Порядок как был: сначала сеансы, потом состояние - иначе после
// Tabs.Shutdown активной вкладки нет и геометрия берётся по запасному пути
// (баг 0022).
func (c *windowCloser) saveAndShutdown() {
	if c.Shutdown != nil {
		c.Shutdown()
	}
	if c.Save != nil {
		c.Save()
	}
}

// onWindowLost завершает приложение после потери окна (SPEC U3 п.8).
//
// Порядок важен: сначала состояние (пока живы виджеты и известна
// геометрия), затем SIGHUP сеансам, затем ожидание их выхода (не дольше
// windowGoneExitWait - иначе SIGKILL от pty-сеансов останется висеть), и
// только потом выход процесса. Ни Close, ни fyne.App.Quit не вызываются:
// они разрушают уже уничтоженное окно (SIGABRT/SIGSEGV в C).
func onWindowLost(c *windowCloser, exit func(int)) {
	if !c.MarkLost() {
		return
	}
	if c.Log != nil {
		c.Log.Warn("window lost: display window is gone, saving state and exiting")
	}
	c.SaveAndShutdown()
	if c.Wait != nil {
		c.Wait(windowGoneExitWait)
	}
	if c.Log != nil {
		c.Log.Info("window lost: exit")
	}
	if exit != nil {
		exit(0)
	}
}

// windowLostDetector решает, потеряно ли окно (SPEC U3 п.8, баг 0021).
//
// Нулевое состояние - «окно ещё не видели»: до первого успешного опроса
// ошибки игнорируются, иначе окно считалось бы потерянным до показа.
type windowLostDetector struct {
	probe  func() error // опрос окна (fyneterm.WindowStateOf)
	needed int          // сколько сбоев подряд считать потерей
	seen   bool         // окно хотя бы раз найдено
	misses int          // сбои подряд
}

// Check опрашивает окно и сообщает, потеряно ли оно.
func (d *windowLostDetector) Check() bool {
	if d.probe == nil {
		return false
	}
	if err := d.probe(); err == nil {
		d.seen = true
		d.misses = 0
		return false
	}
	if !d.seen {
		return false
	}
	d.misses++
	return d.misses >= d.needed
}

// watchWindowLost следит за окном, пока не закроют stop, и вызывает
// onLost один раз, если окно исчезло с дисплея.
//
// Fyne/GLFW о таком событии не сообщают (ни CloseIntercept, ни OnClosed),
// поэтому опрос - единственный способ узнать, что окна больше нет.
func watchWindowLost(stop <-chan struct{}, probe func() error,
	onLost func()) {

	det := &windowLostDetector{probe: probe, needed: windowLostMisses}
	ticker := time.NewTicker(windowLostPoll)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		if det.Check() {
			onLost()
			return
		}
	}
}

// probeWindow проверяет, что окно ещё на дисплее.
func probeWindow() error {
	_, err := fyneterm.WindowStateOf()
	return err
}

// showCloseWindowConfirm показывает модальное подтверждение закрытия окна,
// в котором работают сессии (SPEC U3 п.8, баг 0021).
//
// Тот же вид диалога, что у закрытия вкладки (dialog.go, баг 0139), но
// вопрос - про ОКНО: закрытие убивает все вкладки и плитки сразу. Клавиатура
// (SPEC U13): Esc - «Отмена», Enter - OK («Закрыть окно»); начальный фокус
// остаётся на «Cancel».
func showCloseWindowConfirm(win fyne.Window, sessions int,
	onClose, onCancel func()) *appDialog {

	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	closeAction := func() {
		hide()
		if onClose != nil {
			onClose()
		}
	}
	cancelAction := func() {
		hide()
		if onCancel != nil {
			onCancel()
		}
	}
	keys := newDialogKeys(cancelAction, closeAction)
	closeBtn := newKeyedButton(lang.L("Close Window"), keys.handle, closeAction)
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle, cancelAction)
	cancelBtn.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabel(lang.L("Sessions are still running in this window.")),
		widget.NewLabel(lang.L("Closing the window terminates them.")),
		widget.NewLabel(fmt.Sprintf(lang.L("Running sessions: %d"), sessions)),
	)
	d := showAppDialog(win, dialogOpts{
		Buttons: []fyne.CanvasObject{cancelBtn, closeBtn},
		Width:   460,
		Keys:    keys,
	}, body)
	if d == nil {
		return nil
	}
	pop = d.pop
	win.Canvas().Focus(cancelBtn)
	return d
}
