"""Опыт 14: Windows-сборка PowerShell 7 через ConPTY, без загрузок и cterm."""

import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile


SCRIPT = '''$ErrorActionPreference = 'Stop'
if (-not $IsWindows) { exit 1 }
$result = "CTERM_PS_OK Windows $($PSVersionTable.PSVersion) $(19+23)"
[IO.File]::WriteAllText('proof.txt', $result)
Write-Output $result
exit 23
'''


def check(work, env, mode):
    proof = work / 'proof.txt'
    capture = work / 'first.pty'
    for path in (proof, capture):
        path.unlink(missing_ok=True)
    log = work / 'probe.log'
    with log.open('wb') as out:
        proc = subprocess.run(['wine', 'probe.exe', mode], cwd=work, env=env,
                              stdin=subprocess.DEVNULL, stdout=out, stderr=out, timeout=45)
    diag = log.read_text(errors='replace')
    raw = capture.read_bytes() if capture.exists() else b''
    text = re.sub(rb'\x1b\[[?0-9;]*[A-Za-z]', b'', raw)
    result = proof.read_bytes() if proof.exists() else b''
    match = re.fullmatch(rb'CTERM_PS_OK Windows (7[.]\d+[.]\d+) 42', result)
    if (proc.returncode or not match or result not in text or
            'exit=23 read_end=109' not in diag):
        raise SystemExit(f'FAIL: {mode}, exit={proc.returncode}, proof={result[:120]!r}, '
                         f'PTY={text[-400:]!r}, diagnostics={diag[-450:]!r}')
    print('PASS:', mode, 'PowerShell', match[1].decode(), 'Windows, result 42, exit 23')


def main():
    path = os.environ.get('CTERM_PWSH_EXE')
    if not path:
        print('SKIP: CTERM_PWSH_EXE not set')
        return
    exe = Path(path).resolve()
    if not exe.is_file():
        raise SystemExit('FAIL: invalid CTERM_PWSH_EXE')
    if not shutil.which('wine'):
        print('SKIP: wine not in PATH')
        return
    if not shutil.which('wineserver'):
        raise SystemExit('FAIL: wineserver not in PATH')
    with tempfile.TemporaryDirectory(prefix='cterm-pwsh-') as name:
        work = Path(name).resolve()
        source = Path(__file__).resolve().with_name('probe.c')
        subprocess.run(['x86_64-w64-mingw32-gcc', '-DNTDDI_VERSION=0x0A000006',
                        '-Wall', '-Werror', '-o', work / 'probe.exe', source], check=True)
        (work / 'test.ps1').write_text(SCRIPT, encoding='ascii')
        env = dict(os.environ, WINEPREFIX=str(work / 'prefix'), WINEARCH='win64',
                   WINEDEBUG='-all', WINEDLLOVERRIDES='winemenubuilder.exe,mshtml,winedbg.exe=d',
                   POWERSHELL_TELEMETRY_OPTOUT='1', POWERSHELL_UPDATECHECK='Off',
                   PROBE_CAPTURE='1', CTERM_PWSH_WIN='Z:' + str(exe).replace('/', chr(92)))
        for key in ('PROBE_SECOND', 'PROBE_CLEAR_STD', 'PROBE_WIDE'):
            env.pop(key, None)
        try:
            for mode in ('--pwsh', '--pwsh-interactive'):
                check(work, env, mode)
        finally:
            subprocess.run(['wineserver', '-k', '-w'], env=env, timeout=15, check=True)


if __name__ == '__main__':
    try:
        main()
    except (OSError, subprocess.SubprocessError) as error:
        raise SystemExit(f'FAIL: {error}') from error
