"""0254: первый кадр и изменение ширины клавиши «Скрыть» в Wine."""

import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tempfile
import time

sys.dont_write_bytecode = True
from gui import APP, Stand, wait


def main():
    if not shutil.which('wine'):
        print('SKIP: wine not in PATH')
        return
    if not Path(os.environ.get('XAUTHORITY', '')).parent.name.startswith('xvfb-run.'):
        raise SystemExit('use xvfb-run -a')
    from PIL import Image, ImageChops
    output = Path(tempfile.mkdtemp(prefix='cterm-osk-'))
    print('Artifacts:', output, flush=True)
    with tempfile.TemporaryDirectory(dir=APP.parent) as tmp, (output / 'osk.log').open('w') as log:
        stand = Stand(output, output, log, Path(tmp) / 'prefix')
        stand.title = 'CTermWine-OSK'
        stand.env['LANG'] = 'ru_RU.UTF-8'
        stand.env['LC_ALL'] = 'ru_RU.UTF-8'
        wm = sp.Popen(['fvwm', '-f', os.devnull], stdout=log, stderr=log)
        try:
            for launch in ('first', 'repeat'):
                stand.proc = sp.Popen(['wine', APP, '--mobile', '-T', stand.title, '--verbose'],
                                      env=stand.env, cwd=output, stdout=log, stderr=log)
                stand.wid = wait('mobile window', stand.window, 35)
                for width in (0, 800, 600, 480, 400, 320, 800):
                    if width:
                        stand.run('xdotool', 'windowsize', stand.wid, str(width), '600')
                        time.sleep(0.9)
                    else:
                        stand.shot(launch + '-early')
                        time.sleep(1)
                    stand.shot(launch + '-' + str(width))
                # Для стандартного масштаба окна 320×600 яркие пиксели
                # узкой кнопки должны образовывать сужающийся вниз треугольник.
                def key(width):
                    with Image.open(output / f'{stand.title}-{launch}-{width}.png') as img:
                        w, h = img.size
                        return img.convert('RGB').crop((0, h - 57, w // 10 - 2, h - 10))

                if os.environ.get('FYNE_SCALE', '1') == '1':
                    mask = key(320).getchannel('G').point(lambda x: 255 if x > 155 else 0)
                    rows = [sum(mask.crop((0, y, mask.width, y+1)).getdata()) // 255
                            for y in range(mask.height)]
                    rows = [n for n in rows if n]
                    if len(rows) < 4 or rows != sorted(rows, reverse=True) or rows[0] <= rows[-1]:
                        raise RuntimeError(f'invalid fold icon: {rows}')
                    if ImageChops.difference(key(0), key(800)).getbbox():
                        raise RuntimeError('label not restored after resize')
                stand.type('exit')
                if stand.proc.wait(timeout=15):
                    raise RuntimeError('application exit')
        finally:
            wm.terminate()
            wm.wait(timeout=5)
            sp.run(['wineserver', '-k', '-w'], env=stand.env, timeout=15, check=True)


if __name__ == '__main__':
    main()
