"""После make windows-gui: xvfb-run -a python3 harness/conpty-wine/wallpaper.py."""

import os
from pathlib import Path
import re
import shutil
import subprocess as sp
import sys
import tempfile
import time

if not shutil.which('wine'):
    print('SKIP: wine not in PATH')
    raise SystemExit(0)

from PIL import Image, ImageChops, ImageGrab

sys.dont_write_bytecode = True
from gui import APP, Stand, wait


FILE = 'C:' + chr(92) + 'wallpaper.png'


def pattern(size):
    # Два независимых градиента и номер блока: сдвиг даже на пиксель заметен.
    w, h = size
    return Image.frombytes('RGB', size, bytes(
        channel for y in range(h) for x in range(w)
        for channel in (x * 13 % 256, y * 17 % 256, (x // 256 + 16 * (y // 256)) % 256)))


def interior(rect):
    # Ниже приглашения cmd, вдали от вкладок, краёв и полосы прокрутки.
    x, y, w, h = rect
    return x + w // 5, y + 2 * h // 5, x + 4 * w // 5, y + 4 * h // 5


def compare(stage, actual, expected):
    diff = ImageChops.difference(actual, expected)
    if diff.getbbox():
        i = next(i for i, rgb in enumerate(diff.getdata()) if max(rgb))
        point = i % actual.width, i // actual.width
        raise RuntimeError(f'{stage}: patch {point}: got {actual.getpixel(point)}, '
                           f'expected {expected.getpixel(point)}')


class Wallpaper(Stand):
    def geometry(self):
        # Координаты клиента относительно root, не рамки fvwm.
        info = self.run('xwininfo', '-id', self.wid)
        return tuple(int(re.search(label + r':\s*(-?\d+)', info)[1]) for label in
                     ('Absolute upper-left X', 'Absolute upper-left Y', 'Width', 'Height'))

    def capture(self, stage, ready, desktop=True):
        def sample():
            rect = self.geometry()
            if not ready(*rect):
                return None
            image = ImageGrab.grab(xdisplay=os.environ['DISPLAY']).convert('RGB')
            if rect != self.geometry():
                return None
            image.save(self.output / (stage + '.png'))
            box = interior(rect)
            patch = image.crop(box)
            self.note(stage, rect, 'patch', box)
            if desktop:
                try:
                    compare(stage, patch, self.wall.crop(box))
                except RuntimeError as error:
                    self.note(error)
                    return None  # Перерисовка после WM_MOVE/WM_SIZE асинхронна.
            elif any(hi - lo < 128 for lo, hi in patch.getextrema()[:2]):
                return None
            return rect, image

        return wait(stage, sample)

    def launch(self, source, title, opacity=0):
        self.title = title
        args = ['wine', str(APP), '-c', title + '.yaml', '-g', '80x25', '-T', title,
                '--verbose', '--wallpaper', source, '--opacity', str(opacity), '-e', 'cmd.exe', '/d']
        (self.work / (title + '.yaml')).write_text(
            'tabs:\n  confirm-close: false\nwindow:\n  title-mode: app\n'
            '  wallpaper-blur: 0\n  wallpaper-darken: 0\n')
        self.note('launch:', args)
        self.proc = sp.Popen(args, cwd=self.work, env=self.env, stdin=sp.DEVNULL,
                             stdout=self.log, stderr=sp.STDOUT)
        self.wid = wait(title, self.window, 35)
        time.sleep(1)
        self.run('xdotool', 'windowsize', self.wid, '720', '480')
        self.run('xdotool', 'windowmove', self.wid, '60', '60')
        time.sleep(0.6)

    def close(self):
        self.type('exit')
        if self.proc.wait(timeout=15):
            raise RuntimeError(f'cterm exit={self.proc.returncode}')

    def test(self):
        self.env.pop('CTERM_WINE_WALLPAPER', None)
        self.run('wine', APP, '--version', timeout=60)
        size = tuple(map(int, self.run('xdotool', 'getdisplaygeometry').split()))
        self.wall = pattern(size)
        png = self.output / 'wallpaper.png'
        self.wall.save(png)
        shutil.copyfile(png, Path(self.env['WINEPREFIX']) / 'drive_c' / png.name)

        # setup.go: явный FILE заполняет окно. Только desktop вырезает из
        # того же файла прямоугольник по координатам экрана.
        self.launch(FILE, 'CTermWine-File')
        self.capture('file', lambda x, y, w, h: w > 400 and h > 300, desktop=False)
        self.close()
        self.run('wine', 'reg', 'add', r'HKCU\Control Panel\Desktop', '/v', 'WallPaper',
                 '/t', 'REG_SZ', '/d', FILE, '/f', timeout=20)
        self.launch('desktop', 'CTermWine-Desktop')
        first, before = self.capture('before', lambda x, y, w, h: 0 <= x < 120 and
                                     0 <= y < 140 and w > 400 and h > 300)
        x, y, w, h = first
        self.run('xdotool', 'windowmove', self.wid, '190', '130')
        moved, after = self.capture('moved', lambda a, b, c, d: a > x + 60 and b > y + 20
                                    and (c, d) == (w, h))
        if before.crop(interior(first)).tobytes() == after.crop(interior(moved)).tobytes():
            raise RuntimeError('local pixels did not change on move')
        self.run('xdotool', 'windowsize', self.wid, str(w + 160), str(h + 120))
        resized, final = self.capture('resized', lambda a, b, c, d: c > w + 80 and d > h + 60)
        left, top, right, bottom = zip(*(interior(r) for r in (first, moved, resized)))
        common = max(left), max(top), min(right), min(bottom)
        if common[2] <= common[0] or common[3] <= common[1]:
            raise RuntimeError(f'no common empty screen area: {common}')
        self.note('common:', common)
        compare('move', after.crop(common), before.crop(common))
        compare('resize', final.crop(common), before.crop(common))
        self.close()

        # Файл хоста имеет приоритет над реестром. Проверяем смешивание
        # с чёрным фоном classic по правилам image/draw (альфа 127/255).
        source = self.output / 'host.png'
        host = ImageChops.invert(self.wall)
        host.save(source)
        self.env['CTERM_WINE_WALLPAPER'] = 'Z:' + str(source).replace('/', chr(92))
        self.wall = host.point(lambda v: v * 257 * 128 // (255 * 256))
        self.launch('auto', 'CTermWine-Host', 0.5)
        self.capture('host-half', lambda x, y, w, h: w > 400 and h > 300)
        self.close()


def main():
    if not Path(os.environ.get('XAUTHORITY', '')).parent.name.startswith('xvfb-run.'):
        raise SystemExit('FAIL: run under xvfb-run -a')
    if not APP.is_file():
        raise SystemExit('FAIL: run make windows-gui first')
    output = Path(tempfile.mkdtemp(prefix='cterm-wine-wallpaper-', dir='/tmp'))
    print('Artifacts:', output, flush=True)
    with (tempfile.TemporaryDirectory(dir=APP.parent) as tmp,
          (output / 'wallpaper.log').open('w') as log):
        stand = Wallpaper(output, output, log, Path(tmp) / 'prefix')
        wm = sp.Popen(['fvwm', '-f', os.devnull], stdout=log, stderr=log)
        try:
            stand.test()
        finally:
            try:
                sp.run(['wineserver', '-k', '-w'], env=stand.env, timeout=15, check=True)
            finally:
                wm.terminate()
                wm.wait(timeout=5)
    print('Wallpaper: OK')


if __name__ == '__main__':
    main()
