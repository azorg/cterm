# 08. Факты об устройстве (MVK-2020 / Aurora)

Собрано по результатам работы 19–20.11.2026. Нужно, чтобы не переоткрывать базовые вещи.

## 8.1 Оборудование и ОС

| Параметр | Значение |
|---|---|
| Модель | MVK-2020 (Byterg), variant `aq_ns220`, плата `W1C9` (MT8735A/W) |
| SoC | MediaTek MT6735/MT8737, ARMv7, 4 ядра |
| RAM | 1 960 644 kB (~1.9 ГБ) |
| Диски | eMMC 14.6 ГБ (`mmcblk0`), microSD 29.8 ГБ (`mmcblk1`) |
| Ядро | `3.18.79 #1 SMP PREEMPT Mon Mar 27 14:47:29 UTC 2023 armv7l` |
| ОС | Aurora **4.0.2.340 (Balakovo)** (было 4.0.2.249) |
| Serial | `INS220067941` |
| Экран | 1216×1920 (stride 4864, 32 bpp), ~264 dpi |

## 8.2 Разделы (`/dev/block/platform/mtk-msdc.0/by-name/`)

```
boot p8 (16M)     recovery p9 (16M)   lk p6 (512K)      logo p10 (8M)
items p5 (2M)     system p23 (2.5G)   vendor p22 (512M)  userdata p25 (11G, LVM)
nvdata p19 (32M)  nvram p2 (5M)       metadata p21 (35M) expdb p11 (10M)
tee1 p16 / tee2 p17 (5M)              secro p14 (6M)
protect1 p3 / protect2 p4 (10M)       keystore p15 (8M)  frp p18 (1M)
para p7 (512K)    seccfg p12 (512K)   odmdtbo p20 (16M)  oemkeystore p13 (2M)
flashinfo p26 (16M)                   cache p24 (400M)
```

`userdata` = LVM: `sailfish-root` 2.5 ГБ → `/`, `sailfish-home` 8.5 ГБ → `/home`.

## 8.3 Пути/окружение

* Wayland-сокет lipstick: **`/run/display/wayland-0`** (`WAYLAND_DISPLAY=../../display/wayland-0`
  в окружении lipstick); права `srwxrw-rw- user:privileg`.
* `XDG_RUNTIME_DIR=/run/user/100000` (uid пользователя `user`, он же бывший `defaultuser`).
* Сессионная D-Bus: `unix:path=/run/user/100000/dbus/user_bus_socket`.
* `/home` смонтирован **`noexec`** (`nosuid,nodev,noexec`) → тулчейн/бинарники из `/home`
  не запускаются без `mount -o remount,exec /home`.
* Пользователь: `user` (uid/gid 100000), пароли `user`/`root`/`devel-su` = `1234`.
  SSH: `root@192.168.2.15` (RNDIS) или по Wi-Fi (`192.168.1.x`), `PermitRootLogin yes`.

## 8.4 IMA и подпись кода

* Boot cmdline (заводской):
  ```
  ... selinux=0 ima_appraise=enforce ima_hash=sha256 ima_tcb module.sig_enforce=1 clearmem=on security=diehard ...
  ```
* При `enforce` любой не-ОМР бинарник/скрипт → `EACCES` (execve), `dlopen` своих `.so` →
  `failed to map segment`.
* **Отключение** — правка cmdline **в заголовке boot-образа по смещению `0x40`**
  (поле `0x30..0x3F` — `name[16]`, его нельзя трогать; частая ошибка — писать в `0x38`,
  это ломает `bootopt=` и устройство не грузится):
  ```
  ima_appraise=off  module.sig_enforce=0
  ```
* Рабочий образ: `boot-imaoff-v4.img` (16 МБ, md5 `0ff5bf5bea5e7d8396d1de1cd4467de8`).
* Заводской: `boot-stock-16m.img` (md5 `35c87139ccc8e1a411aeb3ad4380688c`),
  оригинал без паддинга — `boot-stock.img` (md5 `d915a46fd05d2472f1ba1c84e65e86da`).
* Проверка: `cat /proc/cmdline | tr ' ' '\n' | grep -E 'ima_|sig_enforce'`.

## 8.5 Формат boot-образа (для правок)

```
0x0000  ANDROID! header (page_size = 2048)
0x0008  kernel_size (8 066 647)
0x0010  ramdisk_size (4 261 699)
0x0030  name[16]        ← не трогать
0x0040  cmdline[512]    ← сюда писать
0x0240  id[8], 0x0248 extra_cmdline[1024]

0x0800  zImage: magic 0x016f2818 @0x24; stub 0x0000..0x4758
         gzip-payload 0x4758..0x7a1ef8 (7 985 056 байт)
         DTB сразу после payload, totalsize 63 327, конец 0x7b1657 (= kernel_size)
ramdisk: 4 261 699, выровнен на 2048
```

Прошивка: `fastboot flash boot <img>` (fastboot разрешён даже при `unlocked: no`),
либо `dd` в раздел из-под root, либо через preloader/DA (см. §8.6).

## 8.6 Аварийная прошивка через preloader/DA (MTK)

Preloader отдаёт **CDC-ACM** (`/dev/ttyACM*`), протокол MTK:

* handshake `A0 0A 50 05` → `READY` + `5F F5 AF FA`;
* `0xFD` → hw code `0x321` (MT6735); `target config 0x0` → SBC/SLA/DAA **выключены**;
* `0xD8` (GET_TARGET_CONFIG) не поддерживается; `0x70` (SEND_PARTITION_DATA) эхо-подтверждает
  (но обрывать пакет нельзя — preloader зависнет).

`mtkclient` не успевает открыть порт (окно ~2.5 с), поэтому используется **pty-мост**:
`scripts/mtk_bridge7.py` делает handshake и держит сессию, mtkclient работает через
`/tmp/ttyMTK`; `scripts/mtkrun.sh` объединяет шаги.

```bash
# сбросить питание: отключить USB → Power 40–60 с → подключить USB (пойдёт цикл preloader)
scripts/mtkrun.sh w boot boot-stock-16m.img --skipwdt
scripts/mtkrun.sh w boot boot-imaoff-v4.img  --skipwdt
```

Грабли:

* `--skipwdt` обязателен (иначе mtkclient гасит watchdog → вечное зависание);
* запись DA чанками ≤16 КБ (в патче 4 КБ) и ожидание ACK до 5 с;
* `MTK_DA_V5.bin` загружается, stage2 ~0x36620 байт;
* после неудачной сессии preloader часто «висит» → только сброс питания;
* eMMC: 14.6 ГБ, CID `4a54443415010041dcf8c63952068bf7`.

Успешный лог: `Successfully uploaded stage 2` → `Connected to stage2` → `m_emmc_ua_size`
→ `Wrote ... to sector 64512 with sector count 32768`.

## 8.7 Репозитории пакетов

* `ssu lr`: публичные `omp`, `omp-apps`, `hotfixes/aq_ns220`; закрытые
  `omp-hw/adaptation-mediatek-aq_ns220` (401), `pj:hw:common` (401).
* Релизы: 4.0.2.249, 4.0.2.303/310/**340** (последний публичный).
* Файлы: `https://releases.omprussia.ru/releases/<ver>/omp/armv7hl/pj:oss:/armv7hl/<pkg>.rpm`.
* `gpgcheck=0` в zypper-репозиториях.

## 8.8 Что уже менялось в системе (для «чистого» состояния)

* `boot` → образ с `ima_appraise=off`;
* пользователь `defaultuser` переименован в `user` (uid 100000, `/home/user`), бэкап
  `/root/rename-backup/`;
* swap: `/home/swapfile` 2 ГБ + zram 1 ГБ (units `swapfile.service`, `zram-swap.service`);
* установлено: `gcc`, `make`, `git`, `python3`, `rpm-build`, `openssl`, `htop`, `nano`,
  `screen`, `tcpdump`, `strace`, `cmake`, `wayland-devel`, `libxkbcommon-devel`, `gcc-c++`,
  Qt5 devel (частично);
* `/etc/keys/packages/ca.pem` — дописан наш CA (бэкап `ca.pem.orig-omp`), для обхода
  rpm-валидации; при включённом IMA это не помогает (ключ не в `.ima` keyring);
* `hostname` = `MVK-2020.localdomain` (требование rpmbuild).

## 8.9 Что настроено по просьбе пользователя (2026.11.22)

* **sudo** установлен (`zypper install sudo`, версия 1.8.20p2) и разрешён
  основному пользователю: `/etc/sudoers.d/10-user-su` →
  `user ALL=(ALL) ALL`, режим `0440` (пароль — пароль учётной записи).
  Проверка: `printf '1234\n' | sudo -S -k id` → `uid=0`.
  Права `01_keep_zypp_logfile` в `/etc/sudoers.d/` приведены к `0440`
  (иначе `visudo -c` ругался на bad permissions).
* **Ярлык «cterm (debian)»** (`/usr/share/applications/cterm-debian.desktop`,
  из `deploy/cterm-debian.desktop`): `cterm-launcher --mobile
  --mobile-fullscreen -e /usr/local/bin/debian-chroot` — сеанс Debian 12
  (bookworm, armhf) в chroot **внутри** cterm (вкладки, плитки,
  клавиатура, настройки терминала). Ключи `X-Nemo-Application-Type=no-invoker`
  и `[X-Sailjail] Sandboxing=Disabled` — как у основного ярлыка (баг 0131).
* **Локаль в chroot Debian** (`/home/chroot/debian`): поставлен пакет
  `locales`, в `/etc/locale.gen` включён `ru_RU.UTF-8`, выполнены
  `locale-gen` и запись `/etc/default/locale` (`LANG=ru_RU.UTF-8`).
  Проверка: `LC_ALL=ru_RU.UTF-8 date +%A` → `Воскресенье`,
  кириллица в UTF-8 (`d0 a2 …`). Вход через `debian-chroot` из
  cterm наследует `LANG=ru_RU.UTF-8` от лаунчера.

## 8.10 csshd на планшете: запуск через systemd ХОСТА (2026.11.23)

Сервер `csshd` собран под Debian-chroot (`/home/chroot/debian`) и лежит в
`/home/chroot/debian/usr/local/bin/csshd`. Конфигурация — внутри chroot:
`/etc/cssh/csshd.yaml` (порты: `ports: [2222]`; порт 22 на Aurora занят
системным sshd), ключи хоста `/etc/cssh/host-*`, PAM-сервис `csshd`,
служебный пользователь `legacyproject` (uid 999).

**Почему «не запускается сам»**: в chroot НЕТ systemd (нет PID 1 —
`/run/systemd/system` отсутствует), поэтому `/etc/systemd/system/csshd.service`
ВНУТРИ chroot — только копия «для полноценной VM», она не работает. Запускать
сервисы systemd *в chroot* нельзя; работает один из вариантов:

1. (используется) юнит systemd ХОСТА `csshd-chroot.service`
   (`deploy/csshd-chroot.service` в репозитории):
       ExecStart=/usr/local/bin/debian-chroot /usr/local/bin/csshd -D -f /etc/cssh/csshd.yaml
   `debian-chroot` монтирует proc/sys/dev и делает `remount,exec /home`
   (на Aurora /home — noexec), `-D` — передний план для Type=simple,
   `Restart=on-failure` — перезапуск (точки монтирования пересоздаются).
   Установка: `install -m0644 csshd-chroot.service /etc/systemd/system/`,
   `systemctl daemon-reload && systemctl enable --now csshd-chroot`.
2. systemd-nspawn/контейнер с systemd как PID 1 — не требуется.

Проверки (2026.11.23): `systemctl is-active csshd-chroot` → active,
`systemctl is-enabled` → enabled, `netstat -ltn` → `:::2222`;
`systemctl stop` освобождает порт. Клиент: `cssh -p 2222 user@<адрес>`;
PAM chroot'а отвечает, но учётной записи `user` в chroot нет — вход
отклоняется (нужно завести пользователя в chroot или включить
`password-backend: none/shadow` с нужными записями).

ВАЖНО: `-p <порт>` в командной строке ПЕРЕКРЫВАЕТ конфигурацию. Если нужен
порт 2222 — не передавайте `-p` (в конфиге уже 2222) либо передайте
`-p 2222` явно; «запущен на 2226» означало ручной запуск с `-p 2226`.

**Не запускать csshd из сессии параллельно с юнитом** (баг 0156): ручной
процесс живёт в cgroup сессии, а не юнита, и ДЕРЖИТ порт 2222 — следующий
`systemctl start` падает с `bind: address already in use`. Проверка и
зачистка:

    pgrep -f '^/usr/local/bin/csshd'     # кто держит (пусто — никого)
    systemctl stop csshd-chroot; for p in $(pgrep -f '^/usr/local/bin/csshd'); do kill -9 $p; done
    systemctl reset-failed csshd-chroot && systemctl start csshd-chroot

**privsep и /proc в chroot** (баг 0156): монитор запускает worker через
`/proc/self/exe`. Если `/proc` внутри chroot пуст (bind-точка отвалилась —
`/home` на Aurora под autofs), в журнале:

    ERROR csshd/server:951 privsep worker start
      err="privsep executable: readlink /proc/self/exe: no such file or directory"

`debian-chroot` теперь монтирует proc/sys/devpts собственными ФС и проверяет
`[ -e "$R/proc/self" ]` (см. `aurora/scripts/debian-chroot`).

Юнит использует `KillMode=control-group`: `stop`/`restart` убивает и
privsep-воркеры, порт освобождается.

## 8.11 Вход по ключу в csshd из chroot: StrictModes и права корня (2026.11.23)

При `security.strict-modes: true` (умолчание) сервер проверяет владельца и
права ВСЕХ каталогов пути к `~/.cssh/authorized-keys`, **включая корень
chroot**. Дефолтный каталог `/home/chroot/debian` создан пользователем и
имеет `drwxrwxr-x` — StrictModes отвергает такой корень:

    WARN csshd/auth:293 authorized-keys: per-user file skipped
      path=/home/aurora/.cssh/authorized-keys user=user strict=true
      err="unsafe file permissions: / mode 0775"
    (или "unsafe file permissions: / owner uid 1000")

Вход по ПАРОЛЮ при этом работает, а по КЛЮЧУ — «Permission denied
(publickey)». Лечение (один раз, от root):

    chown root:root /home/chroot/debian
    chmod 755 /home/chroot/debian

Проверка входа по ключу без пароля:

    cssh -p 2222 -i ~/.cssh/id-ed25519 -o BatchMode=yes user@<адрес> 'id'

`cssh-copy-id` можно вызывать с публичным путём (`-i keys/id.pub`) — для
проверки и установки он сам берёт приватный ключ рядом (баг 0159).

## 8.9 Оверлей cnet и IPv6 TCP (2026.11.25, ВАЖНО)

Узел оверлея — `node-ns220`, IPv6 `fd00:37a:b722:dbd2:f625:afc2:509e:978e`
(запись добавлена в `/etc/hosts` хоста; см.
`~/work/cnet/doc/test-cluster/{ovl-hosts,test-cluster.txt}`).

**Что работает:** `ping6 node-ns220` (ICMPv6 через `cnet0`), TCP-соединение
до `[node-ns220]:2222` устанавливается.

**Что НЕ работает: TCP поверх IPv6 на самом планшете.** Проверено
2026.11.25 на устройстве:

  - `python3`-сервер, слушающий `[::1]:2527`, и клиент на том же
    устройстве: `connect()` проходит, `recv()` — timeout;
  - `ip6tables -I INPUT 1 -j ACCEPT` (временно) результат не меняет —
    дело не в фильтре (политика INPUT DROP обходится правилом
    `connman-INPUT`, а тест с ACCEPT всё равно падает);
  - `curl -6 http://[::1]:2526/` — `http=000` (timeout);
  - ICMPv6 при этом ходит, IPv4 TCP работает полностью.

Причина — ядро MediaTek `3.18.79` (Aurora 4.0.2.340): TCP-сегменты с
данными по IPv6 не доставляются (похоже на ошибку контрольных сумм/offload
в `tcp_v6`); SYN/ACK проходят, поэтому `ssh`/`cssh` «подключается» и
сразу получает RST при обмене баннерами. Другие узлы оверлея (bigpc, epc)
по IPv6 TCP работают — проблема именно в планшете.

**Следствие:** `cssh root@node-ns220` (через оверлей) на этом устройстве
НЕВОЗМОЖЕН — сервер в chroot получает RST на handshake (в журнале csshd
нет даже строки accept). Обходной (рабочий) канал на 2026.11.25:

    1) USB RNDIS (IPv4): ssh root@192.168.2.15
    2) csshd в Debian chroot на порту 2222:
       cssh -p 2222 root@192.168.2.15           # из хоста midipc
    3) из chroot на хост Aurora и root через sudo:
       ssh user@localhost
       sudo -n <команда>

Если нужен именно оверлей — варианты: (а) пользовательский форвардер
cnet (hijacks: overlay → 127.0.0.1:2222) с csshd, слушающим ТОЛЬКО IPv4;
(б) ждать исправления IPv6 TCP в прошивке/ядре. Оба варианта — вне кода
legacyproject (запись в TODO).

## 8.10 csshd в Debian chroot: сборка и юнит (2026.11.25)

  - бинарник: `CGO_ENABLED=1 go build -tags "gogost no_libcrypto"`
    (на планшете, нативный ARMv7; `no_libcrypto` — чтобы не требовались
    заголовки OpenSSL; gocrypto+gogost даёт ГОСТ). Важно: сборка с
    `CGO_ENABLED=0`/кросс-сборка даёт интерпретатор `ld-linux.so.3`
    (armel) и purego-зависимость `libdl`, а chroot — armhf
    (`ld-linux-armhf.so.3`), бинарник не запускается;
  - установка: `/home/chroot/debian/usr/local/bin/csshd` (старый —
    `csshd.old-*`), конфигурация `/etc/cssh/csshd.yaml` ВНУТРИ chroot
    (`ports: [2222]`, `crypto.mode: gost-preferred`, provider gocrypto);
  - юнит (на хосте Aurora): `/etc/systemd/system/csshd-chroot.service`
    из `deploy/csshd-chroot.service`, `systemctl enable --now`, затем
    `restart`; ExecStart — `debian-chroot /usr/local/bin/csshd -D -f …`;
  - авторизация root: `/home/chroot/debian/root/.cssh/authorized-keys`
    (ключ хоста midipc добавлен 2026.11.25);
  - проверка: `cssh -p 2222 root@192.168.2.15 'id; cat /etc/debian_version'`
    → `uid=0(root)`, `12.15`.
