// File: "probe.c"

// Автономная проба ConPTY. Запускать в отдельном WINEPREFIX с тайм-аутом.
#define _WIN32_WINNT 0x0a00
#include <windows.h>
#include <shellapi.h>
#include <stdio.h>
#include <string.h>
#include <wctype.h>

#define CHECK(call) do { if (!(call)) { \
    fprintf(stderr, "%s: error %lu\n", #call, GetLastError()); return 1; \
} } while (0)

// Чтение должно продолжаться во время ClosePseudoConsole.
static DWORD WINAPI drain(void *pipe)
{
    char buf[1024];
    DWORD n;
    // В автоматическом режиме только этот поток пишет в файл терминала.
    FILE *capture = NULL;
    if (getenv("PROBE_CAPTURE")) {
        capture = fopen(getenv("PROBE_SECOND") ? "second.pty" : "first.pty", "wb");
        if (!capture) return ERROR_OPEN_FAILED;
    }
    while (ReadFile(pipe, buf, sizeof buf, &n, NULL) && n) {
        if (capture) {
            if (fwrite(buf, 1, n, capture) != n) {
                fclose(capture);
                return ERROR_WRITE_FAULT;
            }
        } else fprintf(stderr, "[PTY %lu] %.*s", n, (int)n, buf);
    }
    DWORD end = GetLastError();
    if (capture && fclose(capture)) return ERROR_WRITE_FAULT;
    return end;
}

static int set_grid(HANDLE screen, COORD size)
{
    CONSOLE_SCREEN_BUFFER_INFO info;
    SMALL_RECT rect = {0, 0, size.X - 1, size.Y - 1};
    CHECK(GetConsoleScreenBufferInfo(screen, &info));
    COORD expanded = {max(info.dwSize.X, size.X), max(info.dwSize.Y, size.Y)};
    if (expanded.X != info.dwSize.X || expanded.Y != info.dwSize.Y)
        CHECK(SetConsoleScreenBufferSize(screen, expanded));
    CHECK(SetConsoleWindowInfo(screen, TRUE, &rect));
    if (expanded.X != size.X || expanded.Y != size.Y)
        CHECK(SetConsoleScreenBufferSize(screen, size));
    return 0;
}

// Канал стенда: одна пара координат и событие на сеанс. Следующий запрос
// родитель посылает только после независимого подтверждения наблюдателя.
static HANDLE request, mapping;
static COORD *pending;

static int channel(DWORD pid)
{
    char name[64];
    snprintf(name, sizeof name, "cterm-size-%lu", pid);
    if (pid == GetCurrentProcessId()) {
        mapping = CreateFileMappingA(INVALID_HANDLE_VALUE, NULL, PAGE_READWRITE,
                                     0, sizeof *pending, name);
        CHECK(mapping && GetLastError() != ERROR_ALREADY_EXISTS);
        strcat(name, "-request");
        request = CreateEventA(NULL, FALSE, FALSE, name);
        CHECK(request && GetLastError() != ERROR_ALREADY_EXISTS);
    } else {
        mapping = OpenFileMappingA(FILE_MAP_READ, FALSE, name);
        CHECK(mapping);
        strcat(name, "-request");
        request = OpenEventA(SYNCHRONIZE, FALSE, name);
        CHECK(request);
    }
    pending = MapViewOfFile(mapping, pid == GetCurrentProcessId() ? FILE_MAP_WRITE : FILE_MAP_READ,
                            0, 0, sizeof *pending);
    CHECK(pending);
    return 0;
}

static void close_channel(void)
{
    UnmapViewOfFile(pending);
    CloseHandle(mapping);
    CloseHandle(request);
}

enum launch_mode { NORMAL, RESIZE, ARGS, MISSING_SHELL, PWSH, PWSH_INTERACTIVE };

static int inspect(void)
{
    static const WCHAR *const expected[] = {
        L"--inspect", L"two words", L"Кириллица", L"", L"a\"b", L"last path\\"
    };
    int count;
    WCHAR **args = CommandLineToArgvW(GetCommandLineW(), &count);
    BOOL match = args && count == (int)ARRAYSIZE(expected) + 1;
    for (size_t i = 0; match && i < ARRAYSIZE(expected); ++i)
        match = !wcscmp(args[i + 1], expected[i]);
    LocalFree(args);
    if (!match) {
        if (puts("ARGS_MISMATCH") == EOF || fflush(stdout) == EOF) return 1;
        return 76;
    }
    WCHAR cwd[32768];
    static const WCHAR suffix[] = L"\\Путь с пробелом";
    DWORD len = GetCurrentDirectoryW(ARRAYSIZE(cwd), cwd);
    if (len >= ARRAYSIZE(cwd) || len < ARRAYSIZE(suffix) - 1 ||
        wcscmp(cwd + (len - (ARRAYSIZE(suffix) - 1)), suffix)) {
        if (puts("CWD_MISMATCH") == EOF || fflush(stdout) == EOF) return 1;
        return 75;
    }
    static const WCHAR expected_value[] = L"Значение Ω";
    WCHAR value[ARRAYSIZE(expected_value)];
    len = GetEnvironmentVariableW(L"CTERM_PROBE_VALUE", value, ARRAYSIZE(value));
    if (len != ARRAYSIZE(value) - 1 || wcscmp(value, expected_value)) {
        if (puts("ENV_MISMATCH") == EOF || fflush(stdout) == EOF) return 1;
        return 74;
    }
    return puts("ARGS_OK") == EOF || fflush(stdout) == EOF;
}

// Внутри уже подключённой ConPTY открываем консольные устройства.
// Не меняем стандартные потоки родителя и не передаём команду через /c.
static int launch(enum launch_mode mode)
{
    SECURITY_ATTRIBUTES sa = {sizeof sa, NULL, TRUE};
    DWORD access = GENERIC_READ | GENERIC_WRITE;
    DWORD share = FILE_SHARE_READ | FILE_SHARE_WRITE;
    STARTUPINFOW si = {0};
    si.cb = sizeof si;
    si.dwFlags = STARTF_USESTDHANDLES;
    si.hStdInput = CreateFileW(L"CONIN$", access, share, &sa, OPEN_EXISTING, 0, NULL);
    CHECK(si.hStdInput != INVALID_HANDLE_VALUE);
    si.hStdOutput = CreateFileW(L"CONOUT$", access, share, &sa, OPEN_EXISTING, 0, NULL);
    CHECK(si.hStdOutput != INVALID_HANDLE_VALUE);
    si.hStdError = si.hStdOutput;
    if (mode == RESIZE) {
        COORD size = {101, 37};
        SMALL_RECT rect = {0, 0, size.X - 1, size.Y - 1};
        CHECK(SetConsoleScreenBufferSize(si.hStdOutput, size));
        CHECK(SetConsoleWindowInfo(si.hStdOutput, TRUE, &rect));
    }
    WCHAR shell[MAX_PATH];
    WCHAR command[MAX_PATH + 128] = L"cmd.exe /d /q /k";
    if (mode == PWSH || mode == PWSH_INTERACTIVE) {
        DWORD len = GetEnvironmentVariableW(L"CTERM_PWSH_WIN", shell, ARRAYSIZE(shell));
        CHECK(len && len < ARRAYSIZE(shell));
        if (!((iswalpha(shell[0]) && shell[1] == L':' && shell[2] == L'\\') ||
              (shell[0] == L'\\' && shell[1] == L'\\'))) {
            fprintf(stderr, "CTERM_PWSH_WIN must be an absolute Windows path\n");
            return 1;
        }
        wcscpy(command, mode == PWSH ?
               L"pwsh.exe -NoLogo -NoProfile -NonInteractive -File test.ps1" :
               L"pwsh.exe -NoLogo -NoProfile -NoExit");
    } else if (mode == ARGS) {
        DWORD len = GetModuleFileNameW(NULL, shell, ARRAYSIZE(shell));
        CHECK(len && len < ARRAYSIZE(shell));
        int count;
        WCHAR **args = CommandLineToArgvW(GetCommandLineW(), &count);
        CHECK(args);
        if (count != 3 || wcslen(args[2]) >= ARRAYSIZE(command)) {
            LocalFree(args);
            return 1;
        }
        wcscpy(command, args[2]);
        LocalFree(args);
    } else {
        const WCHAR *name = mode == MISSING_SHELL ? L"\\cterm-probe-missing-shell.exe" : L"\\cmd.exe";
        UINT len = GetSystemDirectoryW(shell, ARRAYSIZE(shell));
        CHECK(len && len + wcslen(name) < ARRAYSIZE(shell));
        wcscat(shell, name);
    }
    PROCESS_INFORMATION pi;
    if (!CreateProcessW(shell, command, NULL, NULL, TRUE, 0, NULL, NULL, &si, &pi)) {
        DWORD err = GetLastError();
        int result = 1;
        if (mode == MISSING_SHELL && err == ERROR_FILE_NOT_FOUND) {
            static const char message[] = "SHELL_NOT_FOUND\r\n";
            DWORD n;
            if (WriteFile(si.hStdOutput, message, sizeof message - 1, &n, NULL) && n == sizeof message - 1)
                result = 73;
        } else fprintf(stderr, "CreateProcessW failed\n");
        CloseHandle(si.hStdInput);
        CloseHandle(si.hStdOutput);
        return result;
    }
    CloseHandle(si.hStdInput);
    CloseHandle(pi.hThread);
    HANDLE handles[] = {pi.hProcess, request};
    for (;;) {
        DWORD result = WaitForMultipleObjects(request ? 2 : 1, handles, FALSE, 15000);
        if (result == WAIT_OBJECT_0) break;
        CHECK(result == WAIT_OBJECT_0 + 1);
        if (set_grid(si.hStdOutput, *pending)) return 1;
    }
    if (request) close_channel();
    CloseHandle(si.hStdOutput);
    DWORD code;
    CHECK(GetExitCodeProcess(pi.hProcess, &code));
    CloseHandle(pi.hProcess);
    if (mode == MISSING_SHELL) return 1;
    return (int)code;
}

// Наблюдатель работает на переднем плане. Сигнал родителю отправляет
// только после измерения очередного размера, без чтения stdin.
static const COORD grids[][4] = {
    {{80, 25}, {125, 41}, {72, 20}, {100, 18}},
    {{80, 25}, {110, 33}, {68, 22}, {95, 19}},
};

static int observe(const char *name)
{
    HANDLE ready = OpenEventA(EVENT_MODIFY_STATE, FALSE, name);
    CHECK(ready);
    HANDLE screen = CreateFileW(L"CONOUT$", GENERIC_READ | GENERIC_WRITE,
                                FILE_SHARE_READ | FILE_SHARE_WRITE, NULL, OPEN_EXISTING, 0, NULL);
    CHECK(screen != INVALID_HANDLE_VALUE);
    const COORD *targets = grids[getenv("PROBE_SECOND") != NULL];
    for (size_t i = 0; i < ARRAYSIZE(grids[0]); ++i) {
        CONSOLE_SCREEN_BUFFER_INFO info;
        COORD grid;
        do {
            Sleep(10);
            CHECK(GetConsoleScreenBufferInfo(screen, &info));
            grid.X = info.srWindow.Right - info.srWindow.Left + 1;
            grid.Y = info.srWindow.Bottom - info.srWindow.Top + 1;
        } while (grid.X != targets[i].X || grid.Y != targets[i].Y ||
                 grid.X != info.dwSize.X || grid.Y != info.dwSize.Y);
        printf("WATCH=%dx%d\n", grid.X, grid.Y);
        fflush(stdout);
        CHECK(SetEvent(ready));
    }
    CloseHandle(screen);
    CloseHandle(ready);
    return 0;
}

// Родитель подключает короткоживущий процесс к той же ConPTY через
// тот же список атрибутов. Дескрипторы терминала не перенаправляем.
static int external_resize(HANDLE writer, WCHAR *exe, STARTUPINFOW *si)
{
    char name[64], input[128];
    snprintf(name, sizeof name, "cterm-grid-%lu", GetCurrentProcessId());
    HANDLE ready = CreateEventA(NULL, FALSE, FALSE, name);
    CHECK(ready && GetLastError() != ERROR_ALREADY_EXISTS);
    snprintf(input, sizeof input, "probe.exe --observe %s\r", name);
    DWORD n;
    CHECK(WriteFile(writer, input, strlen(input), &n, NULL) && n == strlen(input));
    WCHAR commands[][32] = {L"probe.exe --grow", L"probe.exe --shrink", L"probe.exe --mixed"};
    CHECK(WaitForSingleObject(ready, 3000) == WAIT_OBJECT_0);
    for (size_t i = 0; i < ARRAYSIZE(commands); ++i) {
        if (request) {
            // Файлы-барьеры существуют только в каталоге данного прогона.
            BOOL second = getenv("PROBE_SECOND") != NULL;
            if (i == 0 || i == 2) {
                const char *path = !i ? "both.ready" : second ? "first.done" : "second.resized";
                if (!i || second) {
                    const char *file = i ? "second.resized" : second ? "second.ready" : "first.ready";
                    FILE *marker = fopen(file, "w");
                    CHECK(marker);
                    fclose(marker);
                }
                for (int j = 0; j < 500 && GetFileAttributesA(path) == INVALID_FILE_ATTRIBUTES; ++j)
                    Sleep(10);
                CHECK(GetFileAttributesA(path) != INVALID_FILE_ATTRIBUTES);
            }
            *pending = grids[second][i + 1];
            CHECK(SetEvent(request));
            CHECK(WaitForSingleObject(ready, 2000) == WAIT_OBJECT_0);
            continue;
        }
        PROCESS_INFORMATION pi;
        CHECK(CreateProcessW(exe, commands[i], NULL, NULL, FALSE,
                             EXTENDED_STARTUPINFO_PRESENT, NULL, NULL, si, &pi));
        CloseHandle(pi.hThread);
        CHECK(WaitForSingleObject(pi.hProcess, 2000) == WAIT_OBJECT_0);
        DWORD code;
        CHECK(GetExitCodeProcess(pi.hProcess, &code) && code == 0);
        CloseHandle(pi.hProcess);
        CHECK(WaitForSingleObject(ready, 2000) == WAIT_OBJECT_0);
    }
    CloseHandle(ready);
    return 0;
}

static HANDLE interrupted;

static BOOL WINAPI interrupt(DWORD event)
{
    return event == CTRL_C_EVENT && SetEvent(interrupted);
}

int main(int argc, char **argv)
{
    if (argc == 2 && !strcmp(argv[1], "--ctrl")) {
        interrupted = CreateEventW(NULL, TRUE, FALSE, NULL);
        CHECK(interrupted && SetConsoleCtrlHandler(interrupt, TRUE));
        puts("CTRL_READY");
        fflush(stdout);
        CHECK(WaitForSingleObject(interrupted, 15000) == WAIT_OBJECT_0);
        puts("CTRL_RECEIVED");
        fflush(stdout);
        Sleep(3000);
        return 0;
    }
    if (argc >= 2 && !strcmp(argv[1], "--inspect")) return inspect();
    if (argc >= 2 && !strcmp(argv[1], "--args")) return launch(ARGS);
    if (argc == 2 && !strcmp(argv[1], "--missing-shell")) return launch(MISSING_SHELL);
    if (argc == 3 && !strcmp(argv[1], "--worker")) {
        if (channel(strtoul(argv[2], NULL, 10))) return 1;
        return launch(NORMAL);
    }
    if (argc == 3 && !strcmp(argv[1], "--observe")) return observe(argv[2]);
    if (argc == 2 && !strcmp(argv[1], "--flood")) {
        // Как --hold, но при закрытии вкладки вывод ещё идёт.
        static const char line[] = "0123456789abcdef0123456789abcd\r\n";
        char block[128 * (sizeof line - 1)];
        for (size_t i = 0; i < sizeof block; i += sizeof line - 1)
            memcpy(block + i, line, sizeof line - 1);
        HANDLE out = GetStdHandle(STD_OUTPUT_HANDLE);
        CHECK(out && out != INVALID_HANDLE_VALUE);
        CHECK(puts("FLOOD_READY") != EOF && fflush(stdout) == 0);
        ULONGLONG start = GetTickCount64();
        // 4 КиБ за 16 мс, не более 250 КиБ/с в среднем.
        while (GetTickCount64() - start < 10000) {
            DWORD n;
            CHECK(WriteFile(out, block, sizeof block, &n, NULL) && n == sizeof block);
            Sleep(16);
        }
        fprintf(stderr, "flood: timeout waiting for termination\n");
        return 1;
    }
    if (argc == 2 && !strcmp(argv[1], "--hold")) {
        // Дочерний процесс удерживает оболочку до закрытия всей вкладки.
        puts("FOREGROUND_READY");
        fflush(stdout);
        Sleep(10000);
        return 1;
    }
    if (argc == 2 && !strcmp(argv[1], "--child")) return launch(NORMAL);
    if (argc == 2 && !strcmp(argv[1], "--child-resize")) return launch(RESIZE);
    if (argc == 2 && !strcmp(argv[1], "--child-pwsh")) return launch(PWSH);
    if (argc == 2 && !strcmp(argv[1], "--child-pwsh-interactive")) return launch(PWSH_INTERACTIVE);
    BOOL grow = argc == 2 && !strcmp(argv[1], "--grow");
    BOOL shrink = argc == 2 && !strcmp(argv[1], "--shrink");
    BOOL mixed = argc == 2 && !strcmp(argv[1], "--mixed");
    BOOL gui = argc == 2 && !strcmp(argv[1], "--gui-size");
    if (gui || grow || shrink || mixed || (argc == 2 && !strcmp(argv[1], "--size"))) {
        CONSOLE_SCREEN_BUFFER_INFO info;
        HANDLE screen = CreateFileW(L"CONOUT$", GENERIC_READ | GENERIC_WRITE,
                                    FILE_SHARE_READ | FILE_SHARE_WRITE, NULL,
                                    OPEN_EXISTING, 0, NULL);
        CHECK(screen != INVALID_HANDLE_VALUE);
        if (grow || shrink || mixed) {
            // При уменьшении сначала сужаем окно, при увеличении расширяем буфер.
            COORD size = mixed ? (COORD){100, 18} : grow ? (COORD){125, 41} : (COORD){72, 20};
            if (set_grid(screen, size)) return 1;
        }
        CHECK(GetConsoleScreenBufferInfo(screen, &info));
        CloseHandle(screen);
        if (info.dwSize.X != info.srWindow.Right - info.srWindow.Left + 1 ||
            info.dwSize.Y != info.srWindow.Bottom - info.srWindow.Top + 1) {
            fprintf(stderr, "buffer/window mismatch\n");
            return 1;
        }
        printf(gui ? "GRID=%dx%d;\n" : "GRID=%dx%d\n", info.srWindow.Right - info.srWindow.Left + 1,
               info.srWindow.Bottom - info.srWindow.Top + 1);
        return 0;
    }
    BOOL paired = argc == 2 && !strcmp(argv[1], "--paired");
    BOOL external = paired || (argc == 2 && !strcmp(argv[1], "--external"));
    setbuf(stdout, NULL);
    HANDLE in, writer, reader, out;
    CHECK(CreatePipe(&in, &writer, NULL, 0));
    CHECK(CreatePipe(&reader, &out, NULL, 0));
    HANDLE thread = CreateThread(NULL, 0, drain, reader, 0, NULL);
    CHECK(thread);
    HPCON pc = NULL;
    COORD initial = getenv("PROBE_WIDE") ? (COORD){112, 31} : (COORD){80, 25};
    HRESULT hr = CreatePseudoConsole(initial, in, out, 0, &pc);
    fprintf(stderr, "create=%08lx\n", (unsigned long)hr);
    if (FAILED(hr)) return 1;
    CloseHandle(in);
    CloseHandle(out);

    SIZE_T bytes = 0;
    InitializeProcThreadAttributeList(NULL, 1, 0, &bytes);
    STARTUPINFOEXW si = {0};
    si.StartupInfo.cb = sizeof si;
    si.lpAttributeList = HeapAlloc(GetProcessHeap(), 0, bytes);
    CHECK(si.lpAttributeList);
    CHECK(InitializeProcThreadAttributeList(si.lpAttributeList, 1, 0, &bytes));
    CHECK(UpdateProcThreadAttribute(si.lpAttributeList, 0,
          PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, pc, sizeof pc, NULL, NULL));
    PROCESS_INFORMATION pi;
    WCHAR interactive[] = L"cmd.exe /d /q /k";
    WCHAR control[] = L"cmd.exe /d /c probe.exe --size & echo CONTROL_OK & exit 23";
    WCHAR redirect[] = L"cmd.exe /d /c cmd.exe /d /q /k <CONIN$ >CONOUT$ 2>&1";
    WCHAR *cmd = argc == 2 && !strcmp(argv[1], "--control") ? control : interactive;
    if (argc == 2 && !strcmp(argv[1], "--redirect")) cmd = redirect;
    WCHAR shell[MAX_PATH];
    UINT len = GetSystemDirectoryW(shell, MAX_PATH);
    CHECK(len && len < MAX_PATH - 9);
    wcscat(shell, L"\\\\cmd.exe");
    BOOL live = argc == 2 && !strcmp(argv[1], "--live");
    BOOL pwshInteractive = argc == 2 && !strcmp(argv[1], "--pwsh-interactive");
    BOOL pwsh = pwshInteractive || (argc == 2 && !strcmp(argv[1], "--pwsh"));
    WCHAR bridge[64] = L"probe.exe --child";
    if (pwsh) {
        wcscpy(bridge, pwshInteractive ? L"probe.exe --child-pwsh-interactive" : L"probe.exe --child-pwsh");
    } else if (paired) {
        if (channel(GetCurrentProcessId())) return 1;
        swprintf(bridge, ARRAYSIZE(bridge), L"probe.exe --worker %lu", GetCurrentProcessId());
    }
    WCHAR resized[] = L"probe.exe --child-resize";
    if (argc == 2 && (pwsh || external || live || !strcmp(argv[1], "--bridge") || !strcmp(argv[1], "--bridge-resize"))) {
        DWORD count = GetModuleFileNameW(NULL, shell, MAX_PATH);
        CHECK(count && count < MAX_PATH);
        cmd = !strcmp(argv[1], "--bridge-resize") ? resized : bridge;
    }
    // Вариант без унаследованных стандартных потоков родителя.
    if (getenv("PROBE_CLEAR_STD")) {
        CHECK(SetStdHandle(STD_INPUT_HANDLE, NULL));
        CHECK(SetStdHandle(STD_OUTPUT_HANDLE, NULL));
        CHECK(SetStdHandle(STD_ERROR_HANDLE, NULL));
    }
    DWORD flags = EXTENDED_STARTUPINFO_PRESENT;
    if (argc == 2 && !strcmp(argv[1], "--null"))
        si.StartupInfo.dwFlags = STARTF_USESTDHANDLES;
    if (argc == 2 && !strcmp(argv[1], "--detached")) flags |= DETACHED_PROCESS;
    if (argc == 2 && !strcmp(argv[1], "--hidden")) flags |= CREATE_NO_WINDOW;
    if (argc == 2 && !strcmp(argv[1], "--free")) FreeConsole();
    BOOL direct = argc == 2 && !strcmp(argv[1], "--direct");
    if (direct) {
        // Временный процесс удерживает подключение, пока родитель
        // открывает дескрипторы именно этой консоли, а не своей.
        WCHAR helper[] = L"cmd.exe /d /c exit";
        PROCESS_INFORMATION child;
        CHECK(CreateProcessW(shell, helper, NULL, NULL, FALSE, flags | CREATE_SUSPENDED,
                             NULL, NULL, &si.StartupInfo, &child));
        FreeConsole();
        BOOL attached = AttachConsole(child.dwProcessId);
        DWORD attachErr = GetLastError();
        ResumeThread(child.hThread);
        CloseHandle(child.hThread);
        CloseHandle(child.hProcess);
        if (!attached) {
            fprintf(stderr, "attach error=%lu\n", attachErr);
            return 1;
        }
        SECURITY_ATTRIBUTES sa = {sizeof sa, NULL, TRUE};
        DWORD access = GENERIC_READ | GENERIC_WRITE;
        DWORD share = FILE_SHARE_READ | FILE_SHARE_WRITE;
        si.StartupInfo.dwFlags = STARTF_USESTDHANDLES;
        si.StartupInfo.hStdInput = CreateFileW(L"CONIN$", access, share, &sa, OPEN_EXISTING, 0, NULL);
        CHECK(si.StartupInfo.hStdInput != INVALID_HANDLE_VALUE);
        si.StartupInfo.hStdOutput = CreateFileW(L"CONOUT$", access, share, &sa, OPEN_EXISTING, 0, NULL);
        CHECK(si.StartupInfo.hStdOutput != INVALID_HANDLE_VALUE);
        si.StartupInfo.hStdError = si.StartupInfo.hStdOutput;
    }
    CHECK(CreateProcessW(shell, cmd, NULL, NULL, direct, flags,
                         NULL, NULL, &si.StartupInfo, &pi));
    if (direct) {
        CloseHandle(si.StartupInfo.hStdInput);
        CloseHandle(si.StartupInfo.hStdOutput);
        FreeConsole();
    }
    if (external && external_resize(writer, shell, &si.StartupInfo)) return 1;
    if (paired) close_channel();
    DeleteProcThreadAttributeList(si.lpAttributeList);
    HeapFree(GetProcessHeap(), 0, si.lpAttributeList);
    CloseHandle(pi.hThread);
    BOOL second = paired && getenv("PROBE_SECOND") != NULL;
    const char *input = NULL;
    if (pwsh) {
        if (pwshInteractive) input = ".\\test.ps1\rexit 23\r";
    } else {
        if (argc == 2 && !strcmp(argv[1], "--delay")) Sleep(1500);
        hr = ResizePseudoConsole(pc, (COORD){101, 37});
        fprintf(stderr, "resize=%08lx\n", (unsigned long)hr);
        // Эта же проба в дочернем процессе измеряет окно изнутри.
        input = external ? "set /a 19+23\rexit 23\r" : live ?
            "probe.exe --size\rprobe.exe --grow\rprobe.exe --size\r"
            "probe.exe --shrink\rprobe.exe --size\rset /a 19+23\rexit 23\r" :
            "set /a 19+23\r.\\\\probe.exe --size\rexit 23\r";
        if (second) input = "set /a 31+36\rexit 37\r";
    }
    DWORD n, code, eof;
    if (input) CHECK(WriteFile(writer, input, strlen(input), &n, NULL) && n == strlen(input));
    DWORD wait = WaitForSingleObject(pi.hProcess, 10000);
    fprintf(stderr, "wait=%lu\n", wait);
    CHECK(GetExitCodeProcess(pi.hProcess, &code));
    CloseHandle(pi.hProcess);
    CloseHandle(writer);
    ClosePseudoConsole(pc);
    CHECK(WaitForSingleObject(thread, 3000) == WAIT_OBJECT_0);
    CHECK(GetExitCodeThread(thread, &eof));
    CloseHandle(thread);
    CloseHandle(reader);
    fprintf(stderr, "exit=%lu read_end=%lu\n", code, eof);
    return FAILED(hr) || code != (second ? 37 : 23) || eof != ERROR_BROKEN_PIPE;
}

// EOF: "probe.c"
