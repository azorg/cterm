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

int main(int argc, char **argv)
{
    if (argc == 2 && !strcmp(argv[1], "--size")) {
        CONSOLE_SCREEN_BUFFER_INFO info;
        HANDLE screen = CreateFileW(L"CONOUT$", GENERIC_READ | GENERIC_WRITE,
                                    FILE_SHARE_READ | FILE_SHARE_WRITE, NULL,
                                    OPEN_EXISTING, 0, NULL);
        CHECK(screen != INVALID_HANDLE_VALUE);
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
    // Вариант без унаследованных стандартных потоков родителя.
    if (getenv("PROBE_CLEAR_STD")) {
        CHECK(SetStdHandle(STD_INPUT_HANDLE, NULL));
        CHECK(SetStdHandle(STD_OUTPUT_HANDLE, NULL));
        CHECK(SetStdHandle(STD_ERROR_HANDLE, NULL));
    }
    CHECK(CreateProcessW(shell, cmd, NULL, NULL, FALSE, EXTENDED_STARTUPINFO_PRESENT,
                         NULL, NULL, &si.StartupInfo, &pi));
    DeleteProcThreadAttributeList(si.lpAttributeList);
    HeapFree(GetProcessHeap(), 0, si.lpAttributeList);
    CloseHandle(pi.hThread);
    if (argc == 2 && !strcmp(argv[1], "--delay")) Sleep(1500);
    hr = ResizePseudoConsole(pc, (COORD){101, 37});
    fprintf(stderr, "resize=%08lx\n", (unsigned long)hr);
    // Эта же проба в дочернем процессе измеряет окно изнутри.
    const char input[] = "set /a 19+23\r.\\\\probe.exe --size\rexit 23\r";
    DWORD n, code, eof;
    CHECK(WriteFile(writer, input, sizeof input - 1, &n, NULL) && n == sizeof input - 1);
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
