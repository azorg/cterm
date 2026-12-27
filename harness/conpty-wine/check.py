"""Проверка --live, --external и двух одновременных сеансов под Wine."""

import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import time


def regression():
    # Диагностика пришла между двумя блоками последнего измерения.
    stream = (b'WATCH=80x25 WATCH=125x41 WATCH=72x20 WATCH=10'
              b'0x18\nset /a 19+23\n42')
    diag = b'resize=80004001\nwait=0\nexit=23 read_end=109\n'
    verify('--external', 1, stream, diag)
    for bad, extra in ((stream.replace(b'0x18', b'0x19'), b''),
                       (stream[:-2], b'set /a 19+23\n42'),
                       (stream + b'set /a 31+36\n67', b'')):
        try:
            verify('--external', 1, bad, diag + extra)
        except SystemExit:
            continue
        raise AssertionError('invalid terminal output accepted')


def main():
    regression()
    if not shutil.which('wine'):
        print('SKIP: wine not in PATH')
        return
    with tempfile.TemporaryDirectory(prefix='cterm-live-') as name:
        work = Path(name).resolve()
        source = Path(__file__).resolve().with_name('probe.c')
        subprocess.run(['x86_64-w64-mingw32-gcc', '-DNTDDI_VERSION=0x0A000006',
                        '-Wall', '-Werror', '-o', work / 'probe.exe', source], check=True)
        env = dict(os.environ, WINEPREFIX=str(work / 'prefix'), WINEDEBUG='-all',
                   WINEARCH='win64', WINEDLLOVERRIDES='winemenubuilder.exe=d', PROBE_CAPTURE='1')
        for key in ('PROBE_SECOND', 'PROBE_WIDE', 'PROBE_CLEAR_STD'):
            env.pop(key, None)
        try:
            for mode in ('--live', '--external'):
                with (work / 'first.log').open('wb') as output:
                    result = subprocess.run(['wine', 'probe.exe', mode], cwd=work,
                                            env=env, stdout=output, stderr=subprocess.STDOUT,
                                            timeout=45)
                check_result(work, mode, result.returncode)
            paired(work, env)
            subprocess.run(['go', 'build', '-o', work / 'tabs.exe', source.with_name('tabs_windows.go'),
                            source.with_name('resize_windows.go')],
                           env=dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0'),
                           check=True)
            with (work / 'tabs.log').open('wb') as output:
                result = subprocess.run(['wine', 'tabs.exe'], cwd=work, env=env,
                                        stdout=output, stderr=subprocess.STDOUT, timeout=45)
            report = (work / 'tabs.log').read_text(errors='replace')
            if result.returncode or 'PASS:' not in report:
                raise SystemExit(f'FAIL: tabs exit={result.returncode}, log={report[-1200:]}')
            print(report.strip())
        finally:
            subprocess.run(['wineserver', '-k', '-w'], env=env, timeout=15, check=True)


def paired(work, env):
    # Два наблюдателя работают одновременно. Вторая оболочка меняет
    # размер в последний раз только после завершения первой пробы.
    tasks = []
    try:
        for name in ('first', 'second'):
            with (work / f'{name}.log').open('wb') as output:
                tasks.append(subprocess.Popen(
                    ['wine', 'probe.exe', '--paired'], cwd=work,
                    env=env if name == 'first' else dict(env, PROBE_SECOND='1'),
                    stdout=output, stderr=subprocess.STDOUT))
        deadline = time.monotonic() + 8
        while not all((work / f'{n}.ready').exists() for n in ('first', 'second')):
            if time.monotonic() > deadline or any(t.poll() is not None for t in tasks):
                raise SystemExit('FAIL: observers not ready: ' + repr([
                    (work / f'{n}.log').read_bytes()[-500:] for n in ('first', 'second')]))
            time.sleep(0.01)
        (work / 'both.ready').touch()
        check_result(work, 'first', tasks[0].wait(timeout=15))
        if tasks[1].poll() is not None:
            raise SystemExit('FAIL: second session exited early')
        (work / 'first.done').touch()
        check_result(work, 'second', tasks[1].wait(timeout=15))
    finally:
        for task in tasks:
            if task.poll() is None:
                task.kill()
                task.wait()


def check_result(work, mode, code):
    name = 'second' if mode == 'second' else 'first'
    path = work / f'{name}.pty'
    data = path.read_bytes() if path.exists() else b''
    path.unlink(missing_ok=True)
    grids, unsupported = verify(mode, code, data, (work / f'{name}.log').read_bytes())
    print('PASS', mode, grids)
    if unsupported:
        print('LIMIT: ResizePseudoConsole returned E_NOTIMPL')


def verify(mode, code, raw, diag):
    data = re.sub(rb'\x1b\[[?0-9;]*[A-Za-z]', b'', raw).replace(b'\r', b'')
    diag = diag.replace(b'\r', b'')
    grids = re.findall(rb'GRID=(\d+x\d+)', data)
    expected = [b'80x25', b'125x41', b'125x41', b'72x20', b'72x20']
    if mode != '--live':
        grids = re.findall(rb'WATCH=([0-9]+x[0-9]+)', data)
        expected = [b'80x25', b'125x41', b'72x20', b'100x18']
        if mode == 'second':
            expected = [b'80x25', b'110x33', b'68x22', b'95x19']
        if any(cmd in data for cmd in (b'probe.exe --grow', b'probe.exe --shrink', b'probe.exe --mixed')):
            raise SystemExit('FAIL: resize command in terminal input')
    unsupported = b'resize=80004001\n' in diag
    answers = [b'set /a 19+23\n42', b'set /a 31+36\n67']
    second = mode == 'second'
    exit_line = b'exit=37 read_end=109\n' if second else b'exit=23 read_end=109\n'
    if (code != int(unsupported) or grids != expected or
            answers[second] not in data or answers[not second] in data or
            b'wait=0\n' not in diag or exit_line not in diag):
        raise SystemExit(f'FAIL: probe exit={code}, log={data[-1200:]!r}, diag={diag[-500:]!r}')
    return grids, unsupported


if __name__ == '__main__':
    main()
