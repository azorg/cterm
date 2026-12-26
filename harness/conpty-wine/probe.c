// File: "probe.c"

// Автономная проба ConPTY. Запускать в отдельном WINEPREFIX с тайм-аутом.
#define _WIN32_WINNT 0x0a00
#include <windows.h>
#include <stdio.h>
#include <string.h>

#define CHECK(call) do { if (!(call)) { \
    fprintf(stderr, "%s: error %lu\n", #call, GetLastError()); return 1; \
} } while (0)

// Чтение должно продолжаться во время ClosePseudoConsole.
static DWORD WINAPI drain(void *pipe)
{
    char buf[1024];
    DWORD n;
    while (ReadFile(pipe, buf, sizeof buf, &n, NULL) && n)
        fprintf(stderr, "[PTY %lu] %.*s", n, (int)n, buf);
    return GetLastError();
}

// Внутри уже подключённой ConPTY открываем консольные устройства.
// Не меняем стандартные потоки родителя и не передаём команду через /c.
static int launch(BOOL resize)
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
    if (resize) {
        COORD size = {101, 37};
        SMALL_RECT rect = {0, 0, size.X - 1, size.Y - 1};
        CHECK(SetConsoleScreenBufferSize(si.hStdOutput, size));
        CHECK(SetConsoleWindowInfo(si.hStdOutput, TRUE, &rect));
    }
    WCHAR shell[MAX_PATH];
    UINT len = GetSystemDirectoryW(shell, MAX_PATH);
    CHECK(len && len < MAX_PATH - 9);
    wcscat(shell, L"/cmd.exe");
    WCHAR command[] = L"cmd.exe /d /q /k";
    PROCESS_INFORMATION pi;
    CHECK(CreateProcessW(shell, command, NULL, NULL, TRUE, 0, NULL, NULL, &si, &pi));
    CloseHandle(si.hStdInput);
    CloseHandle(si.hStdOutput);
    CloseHandle(pi.hThread);
    CHECK(WaitForSingleObject(pi.hProcess, 8000) == WAIT_OBJECT_0);
    DWORD code;
    CHECK(GetExitCodeProcess(pi.hProcess, &code));
    CloseHandle(pi.hProcess);
    return (int)code;
}

int main(int argc, char **argv)
{
    if (argc == 2 && !strcmp(argv[1], "--child")) return launch(FALSE);
    if (argc == 2 && !strcmp(argv[1], "--child-resize")) return launch(TRUE);
    BOOL grow = argc == 2 && !strcmp(argv[1], "--grow");
    BOOL shrink = argc == 2 && !strcmp(argv[1], "--shrink");
    if (grow || shrink || (argc == 2 && !strcmp(argv[1], "--size"))) {
        CONSOLE_SCREEN_BUFFER_INFO info;
        HANDLE screen = CreateFileW(L"CONOUT$", GENERIC_READ | GENERIC_WRITE,
                                    FILE_SHARE_READ | FILE_SHARE_WRITE, NULL,
                                    OPEN_EXISTING, 0, NULL);
        CHECK(screen != INVALID_HANDLE_VALUE);
        if (grow || shrink) {
            // При уменьшении сначала сужаем окно, при увеличении расширяем буфер.
            COORD size = grow ? (COORD){125, 41} : (COORD){72, 20};
            SMALL_RECT rect = {0, 0, size.X - 1, size.Y - 1};
            if (grow) CHECK(SetConsoleScreenBufferSize(screen, size));
            CHECK(SetConsoleWindowInfo(screen, TRUE, &rect));
            if (shrink) CHECK(SetConsoleScreenBufferSize(screen, size));
        }
        CHECK(GetConsoleScreenBufferInfo(screen, &info));
        CloseHandle(screen);
        printf("GRID=%dx%d\n", info.srWindow.Right - info.srWindow.Left + 1,
               info.srWindow.Bottom - info.srWindow.Top + 1);
        return 0;
    }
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
    WCHAR bridge[] = L"probe.exe --child";
    WCHAR resized[] = L"probe.exe --child-resize";
    if (argc == 2 && (live || !strcmp(argv[1], "--bridge") || !strcmp(argv[1], "--bridge-resize"))) {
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
    DeleteProcThreadAttributeList(si.lpAttributeList);
    HeapFree(GetProcessHeap(), 0, si.lpAttributeList);
    CloseHandle(pi.hThread);
    if (argc == 2 && !strcmp(argv[1], "--delay")) Sleep(1500);
    hr = ResizePseudoConsole(pc, (COORD){101, 37});
    fprintf(stderr, "resize=%08lx\n", (unsigned long)hr);
    // Эта же проба в дочернем процессе измеряет окно изнутри.
    const char *input = live ?
        "probe.exe --size\rprobe.exe --grow\rprobe.exe --size\r"
        "probe.exe --shrink\rprobe.exe --size\rset /a 19+23\rexit 23\r" :
        "set /a 19+23\r.\\\\probe.exe --size\rexit 23\r";
    DWORD n, code, eof;
    CHECK(WriteFile(writer, input, strlen(input), &n, NULL) && n == strlen(input));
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
    return FAILED(hr) || code != 23 || eof != ERROR_BROKEN_PIPE;
}

// EOF: "probe.c"
