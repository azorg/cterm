#!/bin/sh
# Тест сборочно-установочного скрипта RPM для Aurora БЕЗ планшета
# (цели make aurora-rpm / aurora-rpm-install): ssh/scp/rsync подменяются
# заглушками, проверяется КОНТРАКТ вызовов.
#
# Проверяется:
#   1. build: rsync исходников; на планшете — замена GLFW v3.4 на патченный
#      модуль стенда, теги gui,wayland,gles,egl (без gui файлы cmd/cterm не
#      собираются), сборка build-cterm.sh + build-rpm.sh; готовый RPM
#      забирается в дистрибутив (dist/);
#   2. install: RPM передаётся на планшет, установка через
#      `rpm -U --force --nodeps --define '__transaction_validation %{nil}'`
#      (без --force rpm -U не заменит пакет с той же NEVRA), проверяются
#      rpm -q, лаунчер и .desktop; перезапуск — ВСЕГДА с --mobile;
#   3. AURORA_SYNC=0 — исходники не передаются.
#
# Использование: aurora/rpm/aurora-rpm_test.sh
# Код возврата: 0 — контракт соблюдён, 1 — дефект.
set -u

HERE=$(cd "$(dirname "$0")" && pwd)
# Корень репозитория cterm: aurora/rpm -> aurora -> корень (deploy/, doc/man,
# VERSION.txt). Отсюда берутся файлы для проверок ниже.
ROOT=$(cd "$HERE/../.." && pwd)
SCRIPT="$HERE/aurora-rpm.sh"
[ -f "$SCRIPT" ] || {
	echo "skip: нет $SCRIPT"
	exit 0
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin" "$tmp/calls" "$tmp/dist"

# Заглушки: журналируют вызовы; scp «забирает» RPM, ssh выполняет stdin-скрипт
# не выполняя его (только сохраняет текст для проверок).
cat >"$tmp/bin/ssh" <<'STUB'
#!/bin/sh
n=$(ls "$CALLS" | grep -c '^ssh\.' || true)
f="$CALLS/ssh.$n"
printf '%s\n' "$*" >"$f.args"
cat >"$f.stdin"
case " $* " in
*mktemp*) printf '/remote/tmpdir\n' ;;
esac
exit 0
STUB
cat >"$tmp/bin/scp" <<'STUB'
#!/bin/sh
printf '%s\n' "$*" >>"$CALLS/scp.args"
src=""
for a in "$@"; do
	case "$a" in
	*:*) src=${a#*:} ;;
	esac
done
for last; do :; done
case "$last" in
*/)
	mkdir -p "$last" 2>/dev/null
	[ -n "$src" ] && printf 'fake rpm %s\n' "$src" \
		>"$last/$(basename "$src")"
	;;
*)
	mkdir -p "$(dirname "$last")" 2>/dev/null
	printf 'fake rpm %s\n' "$src" >"$last"
	;;
esac
exit 0
STUB
cat >"$tmp/bin/rsync" <<'STUB'
#!/bin/sh
printf '%s\n' "$*" >>"$CALLS/rsync.args"
exit 0
STUB
chmod +x "$tmp/bin/ssh" "$tmp/bin/scp" "$tmp/bin/rsync"

rc=0
fail() {
	echo "FAIL: $*"
	rc=1
}

run() { # run <команда...> — с подменёнными ssh/scp/rsync и окружением
	# cd "$tmp": заглушка scp создаёт каталоги по пути назначения
	# (fake@tablet:/remote/), в корне репозитория им делать нечего.
	( cd "$tmp" && PATH="$tmp/bin:$PATH" CALLS="$tmp/calls" \
		AURORA_HOST=fake@tablet AURORA_PASS= AURORA_DIR=/remote \
		AURORA_VER=9.9.9 AURORA_DIST="$tmp/dist" "$@" )
}

echo "== build: контракт сборки на планшете и доставка в dist/"
run sh "$SCRIPT" build 9.9.9 >/dev/null 2>&1
r=$?
[ "$r" -eq 0 ] || fail "build вернул $r"
[ -s "$tmp/calls/rsync.args" ] || fail "исходники не переданы (rsync)"
[ -s "$tmp/dist/cterm-9.9.9-1.armv7hl.rpm" ] ||
	fail "RPM не попал в dist/ (нет cterm-9.9.9-1.armv7hl.rpm)"

# Текст удалённого скрипта: параметры сборки.
remote=$(cat "$tmp"/calls/ssh.*.stdin 2>/dev/null)
echo "$remote" | grep -q 'build-cterm.sh' ||
	fail "сборка идёт не через scripts/build-cterm.sh (нет патча Fyne)"
echo "$remote" | grep -q 'build-rpm.sh' || fail "RPM не собирается"
# Теги приходят одним аргументом через запятую (ssh склеивает пробелы).
args=$(cat "$tmp"/calls/ssh.*.args 2>/dev/null)
OPT="${AURORA_SYS_HOME:-/home}/opt"
echo "$args" | grep -q "$OPT/go127" ||
	fail "не используется тулчейн стенда (go127): $args"
echo "$args" | grep -q "$OPT/aurora-fyne/go-glfw34" ||
	fail "нет замены GLFW v3.4 на патченный модуль стенда: $args"
echo "$args" | grep -q 'gui,wayland,gles,egl' ||
	fail "нет тегов gui,wayland,gles,egl в вызове планшета: $args"

echo "== install: rpm -U --force, проверки, перезапуск с --mobile"
rm -f "$tmp"/calls/*
run env AURORA_RESTART=1 sh "$SCRIPT" install \
	"$tmp/dist/cterm-9.9.9-1.armv7hl.rpm" >/dev/null 2>&1
r=$?
[ "$r" -eq 0 ] || fail "install вернул $r"
remote=$(cat "$tmp"/calls/ssh.*.stdin 2>/dev/null)
echo "$remote" | grep -q 'rpm -U --force' ||
	fail "нет rpm -U --force (пакет с той же NEVRA не заменится)"
echo "$remote" | grep -q "__transaction_validation" &&
	fail "валидация RPM отключена (недопустимо)"
echo "$remote" | grep -q 'rpm -q cterm' || fail "нет проверки rpm -q"
echo "$remote" | grep -q 'cterm-launcher --mobile' ||
	fail "перезапуск без --mobile (на планшете откроются окна ОС)"
grep -q ':/remote/tmpdir/' "$tmp/calls/scp.args" ||
	fail "RPM не передан в приватный каталог на планшете"
grep -q 'StrictHostKeyChecking=no' "$tmp"/calls/ssh.*.args &&
	fail "проверка ключей SSH отключена"
grep -q 'sshpass' "$tmp"/calls/ssh.*.args &&
	fail "используется sshpass"

echo "== AURORA_SYNC=0: без передачи исходников"
rm -f "$tmp"/calls/*
run AURORA_SYNC=0 sh "$SCRIPT" build 9.9.9 >/dev/null 2>&1
[ -s "$tmp/calls/rsync.args" ] && fail "rsync вызван при AURORA_SYNC=0"

echo "== sync: передаётся дерево репозитория, а не пути legacy-project"
rm -f "$tmp"/calls/*
run sh "$SCRIPT" build 9.9.9 >/dev/null 2>&1
rs=$(cat "$tmp"/calls/rsync.args 2>/dev/null)
echo "$rs" | grep -q -- '--exclude \.git' ||
	fail "нет --exclude .git в вызове rsync: $rs"
echo "$rs" | grep -qE "forked|provider|legacy-project" &&
	fail "rsync передаёт каталоги legacy-project (их нет в cterm): $rs"
echo "$rs" | grep -q "$ROOT/" ||
	fail "rsync передаёт не корень репозитория ($ROOT): $rs"

echo "== build.sh: патченный GLFW v3.4 (Fyne 2.8) под Wayland 1.19"
grep -q 'glfw/v3.4' "$ROOT/aurora/build.sh" ||
	fail "aurora/build.sh не подменяет GLFW v3.4 (replace на модуль стенда)"

echo "== build-rpm.sh: ROOT = корень репозитория (deploy/, doc/man/)"
# Регресс: ROOT считался на уровень выше (наследие, когда cterm жил внутри
# legacy-project) — сборка падала на отсутствии deploy/cterm.desktop. Проверяем
# без настоящего rpmbuild: его заглушка записывает состав будущего пакета.
repo="$tmp/repo"
mkdir -p "$repo/aurora/rpm" "$repo/deploy" "$repo/doc/man"
cp "$HERE/build-rpm.sh" "$HERE/cterm.spec" "$HERE/cterm-launcher.sh" \
	"$repo/aurora/rpm/"
cp "$ROOT/deploy/cterm.desktop" "$ROOT/deploy/cterm-debian.desktop" \
	"$ROOT/deploy/cterm.svg" "$ROOT/deploy/cterm.png" "$repo/deploy/"
cp "$ROOT/doc/man/cterm.1" "$ROOT/doc/man/cterm.yaml.5" "$repo/doc/man/"
printf '9.9.9\n' >"$repo/VERSION.txt"
fakebin="$tmp/arm-bin"
printf '#!/bin/sh\n' >"$fakebin"
chmod +x "$fakebin"
# заглушка rpmbuild: сохраняет список файлов SOURCES/root и делает «RPM»
cat >"$tmp/bin/rpmbuild" <<'STUB'
#!/bin/sh
top=""
for a in "$@"; do
	case "$a" in _topdir*) top=${a#_topdir } ;; esac
done
[ -n "$top" ] || { echo "rpmbuild-stub: нет _topdir" >&2; exit 1; }
[ -d "$top/SOURCES/root" ] || { echo "rpmbuild-stub: нет SOURCES/root" >&2; exit 1; }
(cd "$top/SOURCES/root" && find . -type f | sort) >"$RPMBUILD_LIST"
mkdir -p "$top/RPMS/armv7hl"
: >"$top/RPMS/armv7hl/cterm-9.9.9-1.armv7hl.rpm"
exit 0
STUB
chmod +x "$tmp/bin/rpmbuild"
RPMBUILD_LIST="$tmp/rpm-list" PATH="$tmp/bin:$PATH" \
	sh "$repo/aurora/rpm/build-rpm.sh" "$fakebin" 9.9.9 >/dev/null 2>&1 ||
	fail "build-rpm.sh завершился с ошибкой (ROOT/файлы)"
list=$(cat "$tmp/rpm-list" 2>/dev/null)
for f in ./usr/bin/cterm ./usr/bin/cterm-launcher \
	./usr/share/applications/cterm.desktop \
	./usr/share/icons/hicolor/scalable/apps/cterm.svg \
	./usr/share/icons/hicolor/256x256/apps/cterm.png; do
	echo "$list" | grep -qx "$f" ||
		fail "в RPM не попал $f (ROOT мимо репозитория?): $list"
done
ls "$repo"/aurora/rpm/out/cterm-9.9.9-1*.rpm >/dev/null 2>&1 ||
	fail "RPM не скопирован в aurora/rpm/out"

[ "$rc" = 0 ] && echo "OK: цели aurora-rpm/aurora-rpm-install соблюдают контракт"
exit "$rc"
