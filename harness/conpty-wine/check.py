"""Проверка опытов --live и --external в изолированном Wine, без запуска cterm."""

import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile


def main():
    if not shutil.which('wine'):
        print('SKIP: wine not in PATH')
        return
    with tempfile.TemporaryDirectory(prefix='cterm-live-') as name:
        work = Path(name).resolve()
        source = Path(__file__).resolve().with_name('probe.c')
        subprocess.run(['x86_64-w64-mingw32-gcc', '-DNTDDI_VERSION=0x0A000006',
                        '-Wall', '-Werror', '-o', work / 'probe.exe', source], check=True)
        env = dict(os.environ, WINEPREFIX=str(work / 'prefix'), WINEDEBUG='-all',
                   WINEARCH='win64', WINEDLLOVERRIDES='winemenubuilder.exe=d')
        env.pop('PROBE_WIDE', None)
        env.pop('PROBE_CLEAR_STD', None)
        # Службы Wine могут удерживать каналы после выхода пробы.
        log = work / 'probe.log'
        try:
            for mode in ('--live', '--external'):
                with log.open('wb') as output:
                    result = subprocess.run(['wine', 'probe.exe', mode], cwd=work,
                                            env=env, stdout=output, stderr=subprocess.STDOUT,
                                            timeout=45)
                verify(mode, result.returncode, log.read_bytes())
        finally:
            subprocess.run(['wineserver', '-k', '-w'], env=env, timeout=15, check=True)


def verify(mode, code, raw):
    # Сначала склеиваем блоки, затем убираем управляющие последовательности.
    data = re.sub(rb'\[PTY [0-9]+\] ', b'', raw)
    data = re.sub(rb'\x1b\[[?0-9;]*[A-Za-z]', b'', data).replace(b'\r', b'')
    grids = re.findall(rb'GRID=(\d+x\d+)', data)
    expected = [b'80x25', b'125x41', b'125x41', b'72x20', b'72x20']
    if mode == '--external':
        grids = re.findall(rb'WATCH=([0-9]+x[0-9]+)', data)
        expected = [b'80x25', b'125x41', b'72x20', b'100x18']
        if any(cmd in data for cmd in (b'probe.exe --grow', b'probe.exe --shrink', b'probe.exe --mixed')):
            raise SystemExit('FAIL: resize command in terminal input')
    # Отдельно учитываем ожидаемую ошибку штатного resize Wine 10.
    unsupported = b'resize=80004001\n' in data
    if (code != int(unsupported) or grids != expected or
            b'set /a 19+23\n42' not in data or b'wait=0\n' not in data or
            b'exit=23 read_end=109\n' not in data):
        raise SystemExit(f'FAIL: probe exit={code}, log={data[-1200:]!r}')
    print('PASS', mode, grids)
    if unsupported:
        print('LIMIT: ResizePseudoConsole returned E_NOTIMPL')


if __name__ == '__main__':
    main()
