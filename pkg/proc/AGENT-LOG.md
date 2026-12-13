# AGENT-LOG — журнал ИИ-агента (pkg/proc)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).

2026.11.18 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U3 п.7): новый пакет proc - сведения о процессах для
   заголовков вкладок терминала. Универсальный API (без cgo, без графики):
   Info{Name, Dir} + Title(), Lookup(pid), ForegroundPGID(fd),
   OfTerminal(fd), ошибки ErrUnsupportedPlatform/ErrNoProcess.
 * Платформенный слой разнесён по файлам с build-тегами: lookup_linux.go
   (/proc/<pid>/comm и /proc/<pid>/cwd), foreground_linux.go (ioctl
   TIOCGPGRP через golang.org/x/sys/unix - foreground-процесс, а не
   оболочка), заглушки lookup_other.go/foreground_other.go с описанием
   точек расширения (macOS/BSD: libproc/sysctl; Windows: Toolhelp/PEB
   после ConPTY).
 * ТЕСТЫ: Test_Info_Title, Test_Lookup_Self, Test_Lookup_BadPID,
   Test_ForegroundPGID_BadFD, Test_OfTerminal (реальный pty + sleep:
   виден именно foreground-процесс), Test_OfTerminal_Exited. Кросс-сборка
   GOOS=darwin/windows проверена (заглушки).
 * ДОКУМЕНТИРОВАНО: go doc пакета (doc.go-комментарий в proc.go),
   README.txt/README.md (make doc), Makefile пакета.
