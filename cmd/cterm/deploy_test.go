// File: "deploy_test.go"

//go:build gui

package main

import (
	"os"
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

	// build-rpm.sh обязан ставить оба ярлыка, spec - объявлять их в %files.
	build := readRepoFile(t, "aurora/rpm/build-rpm.sh")
	spec := readRepoFile(t, "aurora/rpm/cterm.spec")
	require.Contains(t, build, "cterm-debian.desktop",
		"ярлык Debian входит в пакет")
	require.Contains(t, spec, "%{_datadir}/applications/cterm-debian.desktop")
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
	require.Contains(t, build, "build-cterm.mod")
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

// EOF: "deploy_test.go"
