"""CT-0067: после make windows-gui — xvfb-run -a python3 harness/conpty-wine/gui.py."""

import os
from pathlib import Path
import re
import shutil
import subprocess as sp
import tempfile
import time


HERE = Path(__file__).resolve().parent
APP = HERE.parents[1] / 'bin' / 'cterm.exe'


def wait(label, check, seconds=12):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        result = check()
        if result:
            return result
        time.sleep(0.25)
    raise RuntimeError(f'timeout: {label}')


class Stand:
    def __init__(self, work, output, log, prefix):
        self.work, self.output, self.log = work, output, log
        self.env = dict(os.environ, WINEPREFIX=str(prefix), WINEARCH='win64',
                        WINEDEBUG='-all', WINEDLLOVERRIDES='winemenubuilder.exe,mshtml,winedbg.exe=d',
                        POWERSHELL_TELEMETRY_OPTOUT='1', POWERSHELL_UPDATECHECK='Off')

    def note(self, *args):
        print(*args, file=self.log, flush=True)

    def run(self, *args, timeout=6, optional=False):
        p = sp.run(args, cwd=self.work, env=self.env, stdin=sp.DEVNULL,
                   stdout=sp.PIPE, stderr=self.log, timeout=timeout, check=not optional)
        return p.stdout.decode(errors='replace').replace('\r', '')

    def window(self):
        if self.proc.poll() is not None:
            raise RuntimeError(f'cterm exited early: {self.proc.returncode}')
        ids = self.run('xdotool', 'search', '--onlyvisible', '--name', self.title,
                       optional=True).split()
        return ids and ids[0]

    def key(self, key):
        # Без WM: XTEST в фокус, не синтетические события --window.
        self.run('xdotool', 'windowfocus', self.wid, 'key', '--clearmodifiers', key)

    def type(self, text, enter=True):
        self.note('input:', text)
        self.run('xdotool', 'windowfocus', self.wid, 'type', '--delay', '45', text)
        if enter:
            self.key('Return')

    def screen(self):
        self.key('ctrl+shift+a')
        self.key('ctrl+shift+c')
        time.sleep(0.2)
        text = self.run('xclip', '-selection', 'clipboard', '-out', optional=True)
        # Снять выделение до Ctrl+C и следующего ввода.
        self.run('xdotool', 'mousemove', '--window', self.wid, '200', '200', 'click', '1')
        self.note('screen:', text.rstrip())
        return text

    def shot(self, stage):
        self.run('import', '-window', self.wid, str(self.output / f'{self.title}-{stage}.png'))

    def calculate(self, expr, answer, ps=False):
        self.type(expr if ps else 'set /a ' + expr)
        # В cmd приглашение может начаться сразу после числа, без перевода строки.
        pattern = re.compile(r'(?m)^\s*' + str(answer) + r'(?=\s|[A-Za-z]:|$)')
        wait(f'{expr} = {answer}', lambda: pattern.search(self.screen()))

    def grid(self, previous=None):
        # Размер именно CONOUT$, не геометрия X11. Проба также сверяет буфер.
        self.type('c:' + chr(92) + 'grid.exe --gui-size')

        def changed():
            grids = re.findall(r'GRID=(\d+x\d+);', self.screen())
            return grids and grids[-1] != previous and grids[-1]

        return wait('console grid', changed)

    def shells(self):
        # tasklist видит только сервер данного WINEPREFIX.
        tasks = self.run('wine', 'tasklist.exe', timeout=10)
        pids = set(re.findall(r'(?im)^\s*(?:cmd|pwsh)\.exe\s+(\d+)\b', tasks))
        self.note('shell PIDs:', sorted(pids))
        return pids

    def tabs(self, ps):
        first = self.shells()
        if len(first) != 1:
            raise RuntimeError(f'expected one shell: {first}')
        for n in range(2):
            self.key('ctrl+shift+t')
            wait('new shell', lambda: len(self.shells() - first) == 1)
            time.sleep(0.6)
            # Дополнительная вкладка всегда запускает COMSPEC, а не -e.
            self.calculate(f'31+{36+n}', 67+n)
            self.shot(f'tab-{n+1}')
            self.key('ctrl+shift+w')
            wait('only original shell remains', lambda: self.shells() == first)
            self.calculate(f'51+{22+n}', 73+n, ps)

    def cyrillic(self):
        # Xvfb обычно без русской раскладки. Вставляем лишь аргумент echo.
        sp.run(['xclip', '-selection', 'clipboard', '-in'], input='Привет'.encode(),
               stdout=sp.DEVNULL, stderr=self.log, timeout=4, check=True)
        time.sleep(0.3)
        self.type('echo ', enter=False)
        self.key('ctrl+shift+v')
        time.sleep(0.3)
        self.key('Return')
        time.sleep(0.8)
        self.key('Return')
        time.sleep(0.5)
        wait('Cyrillic echo', lambda: re.search(r'(?m)^[ \t]*Привет(?:[ \t]|$)', self.screen()))

    def control(self):
        self.title = 'CTermWine-interrupt'
        self.proc = sp.Popen(['wine', str(APP), '-c', 'gui.yaml', '-T', self.title,
                              '-e', 'C:' + chr(92) + 'grid.exe', '--ctrl'], cwd=self.work,
                             env=self.env, stdin=sp.DEVNULL, stdout=self.log, stderr=sp.STDOUT)
        self.wid = wait('interrupt window', self.window, 30)
        wait('control handler', lambda: 'CTRL_READY' in self.screen())
        self.key('ctrl+c')
        wait('Ctrl+C event', lambda: 'CTRL_RECEIVED' in self.screen())
        self.shot('received')
        if self.proc.wait(timeout=15):
            raise RuntimeError('Ctrl+C handler failed')

    def scenario(self, shell, ps=False):
        self.title = 'CTermWine-' + ('pwsh' if ps else 'cmd')
        args = ['wine', str(APP), '-c', 'gui.yaml', '-g', '80x25', '-T', self.title,
                '--verbose', '-e', *shell]
        self.note('launch:', args)
        self.proc = sp.Popen(args, cwd=self.work, env=self.env, stdin=sp.DEVNULL,
                             stdout=self.log, stderr=sp.STDOUT)
        try:
            self.wid = wait('visible cterm', self.window, 35)
            time.sleep(2 if ps else 1)
            if ps:
                self.type('"PSWIN=$IsWindows V=$($PSVersionTable.PSVersion);"')
                wait('Windows PowerShell 7', lambda: re.search(r'PSWIN=True V=7[.]\d+[.]\d+;', self.screen()))
            else:
                self.type('ver')
                wait('cmd version', lambda: self.screen().count('Microsoft Windows') >= 2)
            self.calculate('19+23', 42, ps)
            target = 'ps.txt' if ps else 'cmd.txt'
            token = 'WINDOWS_PS_FILE' if ps else 'WINDOWS_CMD_FILE'
            self.type(f'echo {token} > {target}')
            wait('file from shell', lambda: (self.work / target).is_file() and
                 (self.work / target).read_text(encoding='utf-8-sig').strip() == token)
            self.type('type ' + target)
            wait('file in terminal', lambda: re.search(r'(?m)^\s*' + token + r'(?:\s|$)', self.screen()))
            self.shot('answer')
            before = self.grid()
            self.run('xdotool', 'windowsize', self.wid, '960', '680')
            time.sleep(1)
            self.note('resize:', before, '->', self.grid(before))
            self.tabs(ps)
            if not ps:
                self.type('chcp 65001')
                time.sleep(0.5)
            if not ps:
                self.type('echo unfinished', enter=False)
                self.key('ctrl+c')
                time.sleep(0.5)
            self.calculate('61+24', 85, ps)
            self.cyrillic()
            self.shot('final')
            self.type('exit')
            if self.proc.wait(timeout=15):
                raise RuntimeError(f'cterm exit={self.proc.returncode}')
            wait('shell exit', lambda: not self.shells())
            self.note('PASS:', self.title)
        except Exception:
            self.run('import', '-window', 'root', str(self.output / f'{self.title}-failure.png'),
                     optional=True)
            raise

    def test(self):
        if not APP.is_file():
            raise RuntimeError('run make windows-gui first')
        if not os.environ.get('CTERM_PWSH_EXE'):
            raise RuntimeError('acceptance requires CTERM_PWSH_EXE')
        self.note(self.run('wine', '--version').strip())
        self.note(self.run('wine', APP, '--version', timeout=60).strip())
        (self.work / 'gui.yaml').write_text('tabs:\n  confirm-close: false\nwindow:\n  title-mode: app\n')
        grid = Path(self.env['WINEPREFIX']) / 'drive_c' / 'grid.exe'
        self.run('x86_64-w64-mingw32-gcc', '-DNTDDI_VERSION=0x0A000006', '-o', grid,
                 HERE / 'probe.c', timeout=30)
        self.control()
        self.scenario(['cmd.exe', '/d'])
        path = os.environ.get('CTERM_PWSH_EXE')
        exe = Path(path).resolve()
        if not exe.is_file():
            raise RuntimeError('invalid CTERM_PWSH_EXE')
        self.scenario(['Z:' + str(exe).replace('/', chr(92)), '-NoLogo', '-NoProfile', '-NoExit',
                       '-Command', 'Remove-Module PSReadLine -ErrorAction SilentlyContinue'], ps=True)


def main():
    if not shutil.which('wine'):
        print('SKIP: wine not in PATH')
        return
    if not Path(os.environ.get('XAUTHORITY', '')).parent.name.startswith('xvfb-run.'):
        raise SystemExit('FAIL: run under xvfb-run -a')
    output = Path(tempfile.mkdtemp(prefix='cterm-wine-gui-', dir='/tmp'))
    print('Artifacts:', output, flush=True)
    with (tempfile.TemporaryDirectory(dir=APP.parent) as prefix,
          tempfile.TemporaryDirectory(dir=output) as work,
          (output / 'gui.log').open('w') as log):
        stand = Stand(Path(work), output, log, Path(prefix) / 'prefix')
        wm = sp.Popen(["fvwm", "-f", os.devnull], stdout=log, stderr=log)
        try:
            try:
                stand.test()
            finally:
                sp.run(['wineserver', '-k', '-w'], env=stand.env, timeout=15, check=True)
        except (RuntimeError, OSError, sp.SubprocessError) as error:
            stand.note('FAIL:', error)
            raise SystemExit(f'FAIL: {error}') from error
        finally:
            wm.terminate()
            wm.wait(timeout=5)
    print('GUI: OK')


if __name__ == '__main__':
    main()
