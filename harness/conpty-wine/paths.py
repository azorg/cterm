"""Проверка файлов cterm.exe в одноразовом префиксе Wine под Xvfb."""

import os
from pathlib import Path
import re
import shutil
import subprocess as sp
import tempfile
import time

APP = Path(__file__).resolve().parents[2] / 'bin' / 'cterm.exe'
SEP = chr(92)


def main():
    if not shutil.which('wine'):
        print('SKIP: wine not in PATH')
        return
    if not Path(os.environ.get('XAUTHORITY', '')).parent.name.startswith('xvfb-run.'):
        raise SystemExit('use xvfb-run -a')
    output = Path(tempfile.mkdtemp(prefix='cterm-paths-'))
    print('Artifacts:', output, flush=True)
    with tempfile.TemporaryDirectory(dir=APP.parent) as folder:
        work = Path(folder)
        prefix = work / 'prefix'
        drive = prefix / 'drive_c'
        env = {k: v for k, v in os.environ.items() if not k.startswith(('CTERM_', 'XDG_'))}
        env.update(WINEPREFIX=str(prefix), WINEARCH='win64', WINEDEBUG='-all',
                   WINEDLLOVERRIDES='winemenubuilder.exe,mshtml,winedbg.exe=d')
        wm = sp.Popen(['fvwm', '-f', os.devnull], stdout=sp.DEVNULL, stderr=sp.DEVNULL)

        def run(label, *args, extra=None, mobile=False):
            log = output / (label + '.log')
            with log.open('wb') as f:
                proc = sp.Popen(['wine', APP, *args], cwd=work, env=env | (extra or {}),
                                stdin=sp.DEVNULL, stdout=f, stderr=sp.STDOUT)
                if mobile:
                    for delay in (1, 2):
                        time.sleep(delay)
                        sp.run(['import', '-window', 'root', output / f'{label}-{delay}.png'], check=True)
                    sp.run(['xdotool', 'type', 'exit'], check=True)
                    sp.run(['xdotool', 'key', 'Return'], check=True)
                code = proc.wait(timeout=30)
            text = re.sub(r'\x1b\[[0-9;]*m', '', log.read_text(errors='replace')).replace('\r', '')
            print(label, code, text[-200:] if code else '', flush=True)
            if code and label not in ('home', 'json-home'):
                raise SystemExit(f'FAIL: {label}: {code}')
            return text

        try:
            helptext = run('help', '--help')
            if not (drive / 'users').is_dir():
                raise SystemExit('FAIL: isolated Wine profile not created')
            root = drive / 'Путь с пробелом'
            root.mkdir()
            win = 'C:' + SEP + root.name + SEP
            custom = {'CTERM_CONFIG_FILE': 'chosen.yaml', 'CTERM_CONFIG_DIRS': win}
            custom_help = run('custom-help', '--help', extra=custom)
            run('custom', '--mkconf', extra=custom)
            run('priority', '--config-file', 'cli.yaml', '--config-dir', win, '--mkconf',
                extra={'CTERM_CONFIG': win + 'env.yaml'})
            run('json', '--genconf-json=' + win + 'export.json')
            run('yaml', '--genconf-yaml=' + win + 'export.yaml')
            run('mkconf', '-c', win + 'русский.yaml', '--mkconf')
            (root / 'русский.yaml').write_text('window: {width: 91}\n')
            run('backup', '-c', win + 'русский.yaml', '--mkconf', '--backup')
            run('update', '-c', win + 'русский.yaml', '--updateconf')
            shown = run('log', '-c', win + 'русский.yaml', '--log-file', win + 'журнал.log', '--showconf')
            run('home', '--genconf-yaml=~' + SEP + 'export-home.yaml')
            xdg = run('xdg-help', '--help', extra={'XDG_CONFIG_HOME':str(work / 'linux-config'), 'XDG_STATE_HOME':str(work / 'linux-state')})
            run('profile-help', '--help', extra={'CTERM_CPUPROFILE': win + 'help.cpu'})
            first = run('first', '--mobile', '--verbose', mobile=True)
            repeat = run('repeat', '--mobile', '--verbose', mobile=True)
            run('default', '--mkconf')
            files = [str(p.relative_to(drive)) for p in drive.rglob('*') if p.is_file() and
                     ('cterm' in p.relative_to(drive).parts or root in p.parents or p.name == 'export-home.yaml')]
            errors = []

            def check(label, ok):
                print('PASS' if ok else 'FAIL', label)
                if not ok:
                    errors.append(label)

            check('help: no Unix theme path', not any('~' in line and 'themes' in line for line in helptext.splitlines()))
            check('help: custom config', win + 'chosen.yaml' in custom_help)
            check('help: XDG paths have drive', all(':' in line for line in xdg.split('Files:')[-1].splitlines() if line.startswith(('  config ', '  window state', '  osk state'))))
            check('explicit config-file wins', (root / 'cli.yaml').is_file() and not (root / 'env.yaml').exists())
            check('export home', any(Path(f).name == 'export-home.yaml' for f in files))
            check('read back width', bool(re.search(r'width:\s*91\b', shown)))
            check('first/second state', 'state_used=false' in first and 'state_used=true' in repeat)
            for label, pattern in [('canvas', r'canvas_w=([\d.]+) canvas_h=([\d.]+)'),
                                   ('saved grid', r'window state saved .*cols=(\d+) rows=(\d+)')]:
                before = re.findall(pattern, first)
                after = re.findall(pattern, repeat)
                check('mobile ' + label, bool(before) and before == after)
            check('backup contents', (root / 'русский.yaml.bak').read_text().strip() == 'window: {width: 91}')
            for name in ('export.json', 'export.yaml', 'журнал.log', 'chosen.yaml'):
                check(name, (root / name).is_file())
            for key in ['cterm.yaml','window.yaml','osk.json']:
                actual = next(f for f in files if Path(f).name == key and Path(f).parent.name == 'cterm')
                check(key + ' matches help', 'C:' + SEP + actual.replace('/', SEP) in helptext)
            themes = run('theme-list', '--theme-list', '--theme-dir', win)
            check('theme directory', win + 'русский.yaml' in themes)
            run('json-home', '--genconf-json=~' + SEP + 'export-home.json')
            check('JSON home', any(drive.glob('users/*/export-home.json')))
            run('direct', '-c', win + 'direct.yaml', '--mkconf', extra={'CTERM_CONFIG': win + 'env.yaml'})
            check('explicit -c', (root / 'direct.yaml').exists())
            run('override', '--mobile', '--verbose', mobile=True,
                extra={'CTERM_STATE': win + 'отдельное.yaml'})
            check('window state override', (root / 'отдельное.yaml').is_file())
            check('profile on help: no side effect', not (root / 'help.cpu').exists())
            # Удаляются только специально созданные файлы временного профиля.
            (root / 'env.yaml').write_text('window: {width: 92}')
            (root / 'cli.yaml').write_text('window: {width: 94}')
            run('reset', '--config-file', 'cli.yaml', '--config-dir', win, '--reset',
                extra={'CTERM_CONFIG': win + 'env.yaml'})
            check('reset targets CLI file', (root / 'env.yaml').is_file() and not (root / 'cli.yaml').exists())
            (output / 'files.txt').write_text('\n'.join(files))
            if errors:
                raise SystemExit('FAIL: ' + ', '.join(errors))
        finally:
            sp.run(['wineserver', '-k', '-w'], env=env, timeout=15)
            wm.terminate()
            wm.wait(timeout=5)


if __name__ == '__main__':
    main()
