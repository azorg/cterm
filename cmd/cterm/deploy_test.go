// File: "deploy_test.go"

//go:build gui

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// readRepoFile читает файл из корня модуля (тесты идут в cmd/cterm).
func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", rel))
	require.NoError(t, err, "нет файла %s", rel)
	return string(data)
}

// Test_Desktop_ExecLauncher - регресс баг 0112: пункт меню
// Aurora запускает cterm-launcher с мобильным представлением. Без --mobile
// справка/настройки открываются отдельными окнами ОС и на планшете не
// закрываются; без launcher'а нет EGL_PLATFORM=wayland (E-0037).
func Test_Desktop_ExecLauncher(t *testing.T) {
	desktop := readRepoFile(t, "deploy/cterm.desktop")
	require.Contains(t, desktop, "Exec=cterm-launcher --mobile",
		".desktop запускает лаунчер в мобильном режиме")
	require.Contains(t, desktop, "--mobile-fullscreen",
		"на планшете окно должно быть полноэкранным")
	require.Contains(t, desktop, "TryExec=cterm-launcher",
		"TryExec проверяет наличие лаунчера")
	require.NotContains(t, desktop, "\nExec=cterm ",
		"старого Exec=cterm (без лаунчера и --mobile) быть не должно")
	// Регресс бага 0131: без no-invoker lipstick запускает через
	// invoker/booster, и на NS220 приложение «не стартует» (висит в
	// invoker десятки секунд) - cterm не Qt/booster-приложение.
	require.Contains(t, desktop, "X-Nemo-Application-Type=no-invoker",
		"запуск из меню ОС не должен идти через invoker")
	require.Contains(t, desktop, "[X-Sailjail]",
		"песочница sailjail закрывает Wayland-сокет и GPU")
	require.Contains(t, desktop, "Sandboxing=Disabled")
	require.Contains(t, desktop, "X-Nemo-Single-Instance=no",
		"несколько окон cterm допустимы")

	// Ярлык «cterm (debian)» (запрос 2026.11.22): тот же лаунчер, но
	// с сеансом Debian в chroot; ключи lipstick/sailjail те же (0131).
	debian := readRepoFile(t, "deploy/cterm-debian.desktop")
	require.Contains(t, debian, "Exec=cterm-launcher --mobile",
		"ярлык Debian запускает лаунчер в мобильном режиме")
	require.Contains(t, debian, "-e /usr/local/bin/debian-chroot",
		"сеанс - скрипт входа в chroot")
	require.Contains(t, debian, "X-Nemo-Application-Type=no-invoker")
	require.Contains(t, debian, "Sandboxing=Disabled")

	// Ярлык cterm-debian.desktop (Sandboxing=Disabled) не входит в основной
	// RPM (аудит AUD-2-16): выносится в отдельный пакет разработчика.
	build := readRepoFile(t, "aurora/rpm/build-rpm.sh")
	spec := readRepoFile(t, "aurora/rpm/cterm.spec")
	require.NotContains(t, build, "cterm-debian.desktop",
		"ярлык Debian не должен попадать в основной RPM")
	require.NotContains(t, spec, "%{_datadir}/applications/cterm-debian.desktop",
		"spec не объявляет debian-ярлык в основном пакете")
}

// Test_Desktop_NoStatePinningFlags - ярлык меню не должен задавать
// флаги, которые по SPEC C8 важнее файла состояния окна
// (--opacity, --font-size, --ui-scale, -g/--geometry, -F/--fullscreen).
//
// С таким флагом уровень, выставленный в работающем терминале
// (Ctrl+Shift+comma/period, окно настроек), исправно пишется в
// window.yaml, но НИКОГДА не применяется: при каждом запуске действует
// флаг - «уровень прозрачности не сохраняется» (замечание пользователя
// 2026.11.23 на планшете NS220, где в ярлыке оказалось --opacity 0.7).
// Стартовое значение задаётся один раз (флаг, затем window.yaml), а в
// ярлыке его быть не должно.
func Test_Desktop_NoStatePinningFlags(t *testing.T) {
	pinning := []string{
		"--opacity", "--font-size", "--ui-scale",
		"--geometry", "-g", "--full-screen", "--fullscreen", "-F",
	}
	for _, rel := range []string{
		"deploy/cterm.desktop",
		"deploy/cterm-debian.desktop",
		"deploy/cterm-linux.desktop",
	} {
		for _, line := range strings.Split(readRepoFile(t, rel), "\n") {
			if !strings.HasPrefix(line, "Exec=") {
				continue
			}
			args := strings.Fields(strings.TrimPrefix(line, "Exec="))
			for _, arg := range args {
				for _, p := range pinning {
					bad := arg == p || strings.HasPrefix(arg, p+"=")
					require.False(t, bad, "%s: аргумент %q важнее файла "+
						"состояния (SPEC C8), изменение из терминала не "+
						"применится", rel, arg)
				}
			}
		}
	}
	// Лаунчер без аргументов подставляет мобильное представление:
	// собственных флагов состояния у него быть не должно.
	launcher := readRepoFile(t, "aurora/rpm/cterm-launcher.sh")
	require.NotContains(t, launcher, "--opacity",
		"лаунчер не задаёт прозрачность: иначе уровень не сохраняется")
}

// Test_AuroraRPM_InstallsLauncher - регресс бага 0115: в
// RPM обязаны попасть и лаунчер, и .desktop, который его вызывает, иначе
// запуск из меню ОС идёт без EGL_PLATFORM=wayland (SIGABRT libhybris).
func Test_AuroraRPM_InstallsLauncher(t *testing.T) {
	build := readRepoFile(t, "aurora/rpm/build-rpm.sh")
	require.Contains(t, build, `install -m 755 "$HERE/cterm-launcher.sh"`,
		"лаунчер ставится исполняемым")
	require.Contains(t, build, "cterm.desktop",
		"пункт меню входит в пакет")

	spec := readRepoFile(t, "aurora/rpm/cterm.spec")
	require.Contains(t, spec, "%{_bindir}/cterm-launcher",
		"лаунчер объявлен в %files")

	launcher := readRepoFile(t, "aurora/rpm/cterm-launcher.sh")
	require.Contains(t, launcher, "EGL_PLATFORM=wayland",
		"лаунчер выставляет EGL_PLATFORM=wayland")
	require.Contains(t, launcher, "unset LD_LIBRARY_PATH",
		"лаунчер снимает LD_LIBRARY_PATH сессии")
	require.Contains(t, launcher, "retry with software rendering",
		"при падении GPU-пути лаунчер пробует программный рендеринг")
	require.Contains(t, launcher, "launcher.log",
		"вывод пишется в журнал: из меню ОС терминала нет")
}

// Test_BuildScript_UsesPatchedFyne - регресс бага 0113:
// обычная сборка обязана идти с ПАТЧЕННЫМ Fyne (KeepFocusOnTap) через
// временный modfile: иначе тап по экранной клавиатуре снимает фокус и
// каретку в полях ввода.
func Test_BuildScript_UsesPatchedFyne(t *testing.T) {
	build := readRepoFile(t, "scripts/build-cterm.sh")
	require.Contains(t, build, "patch-fyne.sh",
		"скрипт сборки применяет патч Fyne")
	require.Contains(t, build, "-modfile",
		"патч подключается временным modfile (go.mod не меняется)")
	require.Contains(t, build, "build.mod")
	require.Contains(t, build, "mktemp -d")
	require.Contains(t, build, "fyne.io/fyne/v2=",
		"replace указывает на патченную копию Fyne")

	patch := readRepoFile(t, "patches/fyne-nofocus.patch")
	require.Contains(t, patch, "KeepFocusOnTap",
		"патч добавляет опт-аут KeepFocusOnTap")
	require.Contains(t, patch, "ignore = ignore || found",
		"патч не затирает ignore результатом поиска фокуса (иначе "+
			"KeepFocusOnTap игнорируется)")
}

// Test_Desktop_StartupNotifyClass - регресс бага 0012: WM_CLASS окна
// задаётся из window.name (setX11WindowClass, SPEC X9), поэтому
// StartupWMClass в .desktop обязан совпадать с умолчанием window.name.
// Иначе WM не связывает окно с пунктом меню, а startup-последовательность
// (StartupNotify=true) не закрывается по классу окна.
func Test_Desktop_StartupNotifyClass(t *testing.T) {
	name := cterm.DefaultConfig().Window.Name
	require.NotEqual(t, "", name, "default window.name must be set")
	for _, rel := range []string{
		"deploy/cterm.desktop",
		"deploy/cterm-debian.desktop",
		"deploy/cterm-linux.desktop",
	} {
		text := readRepoFile(t, rel)
		require.Contains(t, text, "StartupWMClass="+name,
			rel+": класс окна должен совпадать с window.name")
		require.Contains(t, text, "StartupNotify=true",
			rel+": лаунчер создаёт startup-последовательность")
	}
}

// Test_Desktop_AppID - регресс бага 0014: app_id окна обязан совпадать с
// именем пункта меню и StartupWMClass. Fyne передаёт UniqueID приложения в
// glfw.WaylandAppID, патченный GLFW (wl_shell, Aurora) - в
// wl_shell_surface.set_class, а lipstick по app_id находит .desktop и берёт
// из него иконку. app.New() даёт пустой id, Fyne подставляет
// "missing-id-<время>", и в свотчере рисуется подстановка вместо "$_".
func Test_Desktop_AppID(t *testing.T) {
	require.NotEqual(t, "", appID, "app id must not be empty")
	require.Equal(t, "cterm", appID,
		"app id must match deploy/cterm.desktop without extension")
	for _, rel := range []string{
		"deploy/cterm.desktop",
		"deploy/cterm-debian.desktop",
		"deploy/cterm-linux.desktop",
	} {
		text := readRepoFile(t, rel)
		require.Contains(t, text, "StartupWMClass="+appID,
			rel+": StartupWMClass must match the app id")
	}
	// app_id в приложении задаётся через app.NewWithID, а не app.New.
	main := readRepoFile(t, "cmd/cterm/main.go")
	require.Contains(t, main, "app.NewWithID(appID)",
		"Fyne app id must be set explicitly")
	// На Aurora окно создаётся через wl_shell, app_id применяется только
	// этим вызовом (xdg-shell в прошивке нет).
	patch := readRepoFile(t, "aurora/patches/glfw-wl-shell.patch")
	require.Contains(t,
		patch,
		"wl_shell_surface_set_class(window->wl.shellSurface, window->wl.appId)",
		"patched GLFW must call set_class for wl_shell windows")
}

// Test_Desktop_LinuxEntry - регресс 2026.12.04 («после sudo make install
// пропадает ярлык на рабочем столе»): рабочие столы (fly на Astra, KDE,
// GNOME folder-view) СКРЫВАЮТ пункт, если TryExec не находится. Прежний
// `make install` ставил desktop-файл Aurora с TryExec=cterm-launcher,
// которого на настольном Linux нет, - ярлык исчезал.
//
// Теперь для настольного Linux есть отдельный шаблон
// deploy/cterm-linux.desktop: бинарник запускается напрямую по
// абсолютному пути, @BINDIR@ подставляет `make install`.
func Test_Desktop_LinuxEntry(t *testing.T) {
	text := readRepoFile(t, "deploy/cterm-linux.desktop")
	// Действующие строки (без комментариев): именно их читает ОС.
	var active []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "#") {
			active = append(active, line)
		}
	}
	live := strings.Join(active, "\n")
	require.Contains(t, live, `Exec="@BINDIR@/cterm"`,
		"Exec подставляет каталог установки (make install) и закавычен")
	require.Contains(t, live, "TryExec=@BINDIR@/cterm",
		"TryExec обязан указывать на тот же бинарник: иначе рабочий стол "+
			"скрывает ярлык")
	require.NotContains(t, live, "cterm-launcher",
		"на десктопе нет cterm-launcher - пункт с ним не отображается")
	require.NotContains(t, live, "--mobile",
		"мобильный режим - только для Aurora/NS220")
	require.NotContains(t, live, "X-Nemo-Application-Type",
		"ключи lipstick нужны только на Aurora")
	require.Contains(t, live, "Path=@HOME@",
		"рабочий каталог ярлыка подставляет make install: иначе запуск "+
			"с рабочего стола получает каталог рабочего стола")
	require.Contains(t, live, "Icon=@ICON@",
		"иконка подставляется абсолютным путём: тема hicolor в "+
			"$(PREFIX)/share может не находиться")
	require.Contains(t, live, "Categories=System;TerminalEmulator;")

	// Ровно по одной строке Exec/TryExec: разбор ОС берёт первую.
	exec := 0
	try := 0
	for _, line := range active {
		if strings.HasPrefix(line, "Exec=") {
			exec++
		}
		if strings.HasPrefix(line, "TryExec=") {
			try++
		}
	}
	require.Equal(t, 1, exec, "ровно одна строка Exec")
	require.Equal(t, 1, try, "ровно одна строка TryExec")

	// make install: ставит шаблон с подстановкой @BINDIR@ и кладёт ярлык
	// на рабочий стол пользователя.
	mk := readRepoFile(t, "Makefile")
	require.Contains(t, mk, "DESKTOP_ENTRY ?= deploy/cterm-linux.desktop",
		"install берёт десктопный шаблон, а не Aurora-пункт")
	require.Contains(t, mk, `"s|@BINDIR@|$$bindir_esc|g"`,
		"@BINDIR@ подставляется из PREFIX (с экранированием sed)")
	require.Contains(t, mk, `"s|@ICON@|$$icon_esc|g"`,
		"@ICON@ подставляется абсолютным путём к PNG (с экранированием sed)")
	require.Contains(t, mk, "/^Path=@HOME@$$/d",
		"в системном пункте меню Path удаляется: у каждого свой дом")
	require.Contains(t, mk, "install -m 0644 deploy/cterm.png",
		"PNG ставится в hicolor/256x256/apps")
	require.Contains(t, mk, "scripts/install-desktop-icon.sh",
		"ярлык на рабочем столе ставится скриптом")
	require.NotContains(t, mk,
		"install -m 0644 deploy/cterm.desktop $(DESTDIR)$(PREFIX)/share/applications/",
		"Aurora-пункт с cterm-launcher не ставится через make install")
	require.Contains(t, readRepoFile(t, "scripts/install-desktop-icon.sh"),
		"xdg-user-dir DESKTOP", "каталог рабочего стола берётся из XDG")
}

// Test_InstallDesktopIcon_Script - поведение scripts/install-desktop-icon.sh:
// установка подставляет @BINDIR@ и делает ярлык исполняемым, --remove его
// удаляет. Регресс правки 2026.12.04: в `make uninstall` скрипт получал
// лишний аргумент, позиции сдвигались, и sudo-установка удаляла
// /root/Desktop вместо ярлыка пользователя.
func Test_InstallDesktopIcon_Script(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join("..", "..", "scripts", "install-desktop-icon.sh")
	entry := filepath.Join("..", "..", "deploy", "cterm-linux.desktop")
	target := filepath.Join(dir, "cterm.desktop")
	home := t.TempDir()
	cmd := exec.Command("sh", script, entry, "/opt/bin", dir, "", "")
	cmd.Env = append(os.Environ(), "HOME="+home)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "install: %s", out)

	data, err := os.ReadFile(target)
	require.NoError(t, err, "ярлык не создан")
	require.Contains(t, string(data), `Exec="/opt/bin/cterm"`,
		"@BINDIR@ подставлен из аргумента и Exec закавычен")
	require.Contains(t, string(data), "Path="+home,
		"@HOME@ подставлен: терминал стартует в домашнем каталоге")
	require.Contains(t, string(data),
		"Icon=/opt/share/icons/hicolor/256x256/apps/cterm.png",
		"@ICON@ подставлен абсолютным путём (тема hicolor может не найтись)")
	require.NotContains(t, string(data), "@BINDIR@", "плейсхолдеров не осталось")
	require.NotContains(t, string(data), "@HOME@", "плейсхолдеров не осталось")
	require.NotContains(t, string(data), "@ICON@", "плейсхолдеров не осталось")
	info, err := os.Stat(target)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0755), info.Mode().Perm(),
		"ярлык должен быть исполняемым")

	// Лишние пустые аргументы (как в `make uninstall`) позиции не сдвигают.
	out, err = exec.Command("sh", script, "--remove", "", "", dir, "", "").
		CombinedOutput()
	require.NoError(t, err, "remove: %s", out)
	_, err = os.Stat(target)
	require.True(t, os.IsNotExist(err), "ярлык должен быть удалён")

	// Чужой файл с тем же именем не перезаписывается.
	require.NoError(t, os.WriteFile(target, []byte("[Desktop Entry]\nName=other\n"),
		0o644))
	out, err = exec.Command("sh", script, entry, "/opt/bin", dir, "", "").
		CombinedOutput()
	require.NoError(t, err, "install over foreign: %s", out)
	data, err = os.ReadFile(target)
	require.NoError(t, err)
	require.Contains(t, string(data), "Name=other", "чужой ярлык не тронут")
}

// EOF: "deploy_test.go"
