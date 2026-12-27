# Makefile для cterm - эмулятора терминала на Go/Fyne.
#
# Цели: make help. Сборка бинарника - только в bin/.
# Версия и git hash попадают в бинарь (корневой пакет version) через -ldflags.

# Вывод make и вспомогательных утилит - английский: сообщения самого make,
# go tool и pandoc локализуются по LC_MESSAGES, поэтому фиксируем C.
# Тексты проекта (справка, ошибки) и так английские (CODING-STANDARD §1).
export LC_ALL = C

# Цель по умолчанию: обычный `make` собирает приложение (bin/cterm).
.DEFAULT_GOAL := all

PRJ          := github.com/azorg/cterm
VERSION_FILE := VERSION.txt
VERSION      := $(shell cat $(VERSION_FILE) 2>/dev/null | tr -d '[:space:]')
GIT_HASH     := $(shell git rev-parse --short HEAD 2>/dev/null)
BUILD_TIME   := $(shell date '+%Y.%m.%d-%H:%M')

GO        ?= go
TAGS      ?= gui
BIN       ?= bin/cterm
PREFIX    ?= /usr/local
DESTDIR   ?=
# Пункт меню для настольного Linux (Aurora ставит deploy/cterm.desktop
# через RPM: там запуск идёт через cterm-launcher).
DESKTOP_ENTRY ?= deploy/cterm-linux.desktop
# Куда положить ярлык на рабочем столе. Пусто - вычислить: при
# `sudo make install` - каталог рабочего стола пользователя $SUDO_USER.
DESKTOP_DIR ?=
MANUAL_OUT ?= doc/manual/dist

LDFLAGS := -s -w \
	-X $(PRJ)/version.Version=$(VERSION)
ifneq ($(GIT_HASH),)
LDFLAGS += -X $(PRJ)/version.GitHash=$(GIT_HASH)
endif
ifneq ($(BUILD_TIME),)
LDFLAGS += -X $(PRJ)/version.BuildTime=$(BUILD_TIME)
endif

# Таймаут тестов: полный GUI/race-прогон cmd/cterm занимает ~10 минут.
TEST_TIMEOUT ?= 25m

# Пакеты, зависящие от Fyne (cgo + GUI): под -race они тяжёлые, в CI
# прогоняются отдельно/не прогоняются (раннер 7 ГБ падал с SIGTERM 143).
# Список получен: go list -deps ./... | grep fyne.io/fyne/v2.
FYNE_PKGS := $(PRJ) $(PRJ)/cmd/cterm \
	$(PRJ)/pkg/fynelayout $(PRJ)/pkg/fynelog $(PRJ)/pkg/fyneosk \
	$(PRJ)/pkg/fyneterm $(PRJ)/pkg/fynetouch
RACE_PKGS := $(filter-out $(FYNE_PKGS),$(shell $(GO) list ./...))

COVER_FILE := test-cover.out
COVER_HTML := test-cover.html

.PHONY: help all prepare check api-check api-write trace trace-check ci cross windows-gui arch index index-test build build-gui build-patched run demo install uninstall readme readme-check \
	test test-gui test-race test-race-gui cover fmt simplify vet confdocs confdocs-check \
	code-docrefs \
	harness harness-full harness-list \
	test-confdocs doc manual man aurora clean distclean \
	aurora-rpm aurora-rpm-install aurora-install-rpm test-aurora \
	sast sast-gate sast-update docs-check metrics secdev-check

help:
	@echo "cterm $(VERSION) - targets:"
	@echo "  make               - same as 'make build' (default goal)"
	@echo "  make prepare       - build dependencies, root only (X11/OpenGL/Wayland headers,"
	@echo "                       Xvfb, mingw, pandoc, Go >= 1.27): sudo make prepare"
	@echo "                       PREPARE_ARGS='--dry-run' previews, '--minimal' build only"
	@echo "  make build         - bin/cterm (go build, tag $(TAGS))"
	@echo "  make ci            - build + vet + arch + test + test-gui (как в CI)"
	@echo "  make cross         - кросс-сборка: windows (nocgo), darwin/linux-armv7 (без Fyne)"
	@echo "  make windows-gui   - GUI под Windows (cgo + mingw; ConPTY пока нет)"
	@echo "  make check         - fmt + simplify + vet + arch + doc + sast + docs-check"
	@echo "  make build-patched - build with patched Fyne (focusless on-screen keyboard)"
	@echo "  make run           - build and run"
	@echo "  make demo          - demo host: terminal + journal (cmd/cterm-demo)"
	@echo "  make test          - go test ./... (without GUI tests)"
	@echo "  make test-gui      - go test -tags $(TAGS) ./... (GUI and packaging)"
	@echo "  make test-race     - tests under -race (non-GUI packages)"
	@echo "  make test-race-gui - GUI packages under -race (needs Xvfb)"
	@echo "  make harness       - e2e stand runs under own Xvfb (no stress/HiDPI)"
	@echo "  make harness-full  - full e2e stand run: + HiDPI and find / stress (long)"
	@echo "  make harness-list  - list e2e stands (harness/*.sh) and their purpose"
	@echo "  make cover         - per-package and total coverage + $(COVER_HTML)"
	@echo "  make fmt simplify vet - formatting and static checks"
	@echo "  make readme        - README пакетов (godocmd + go doc -all)"
	@echo "  make man           - check man pages (render if man is installed)"
	@echo "  make arch          - import guard (self-contained module, layers)"
	@echo "  make index         - build code/docs index (tools/ctermidx, doc/ai/index)"
	@echo "  make confdocs      - generate YAML key comments (pkg/confdoc)"
	@echo "  make manual        - manual: txt/odt/pdf from manual/*.md (pandoc)"
	@echo "  make sast-gate     - secrets/SAST gate against doc/ai/quality/SAST-BASELINE.tsv"
	@echo "  make secdev-check  - secure development artifacts (SPEC-F/J, checklist, audit)"
	@echo "  make docs-check    - MD-01 lists and anonymization checks (ai-rnd tools)"
	@echo "  make features-check - FEATURES.pdf freshness (fingerprint + version, REQ-DOC-003)"
	@echo "  make features-pdf  - rebuild FEATURES.pdf from FEATURES.md (derived artifact)"
	@echo "  make metrics       - append row to doc/ai/quality/METRICS-HISTORY.tsv"
	@echo "  make install       - install $(BIN) into $(DESTDIR)$(PREFIX) (build first; sudo only for the install)"
	@echo "                       + menu entry + desktop icon of the invoking user"
	@echo "  make uninstall     - remove installed files"
	@echo "  make aurora        - build for Aurora OS (requires the stand: aurora/env.sh)"
	@echo "  make aurora-rpm    - build cterm RPM on the tablet (ssh/rsync; dist/)"
	@echo "  make aurora-rpm-install - install the newest dist/*.rpm on the tablet"
	@echo "  make test-aurora   - Aurora build/rollout scripts contract tests (no tablet)"
	@echo "  make clean         - build and coverage artifacts"

# all - сборка приложения (цель по умолчанию).
all: build

# prepare - зависимости СБОРКИ (root): компилятор, заголовки
# X11/OpenGL/EGL/GLES/Wayland (Fyne/GLFW), Xvfb и xdotool (стенды), mingw-w64
# (make windows-gui), pandoc (make doc) и Go >= 1.27, если его нет.
# Только подготовка окружения: проект не собирается, репозиторий не
# меняется. Аргументы скрипта - через PREPARE_ARGS (например --dry-run).
PREPARE_ARGS ?=
prepare:
	@sh scripts/cterm-prepare.sh $(foreach a,$(PREPARE_ARGS),"$(a)")

# arch - страж зависимостей: модуль самодостаточен, слои соблюдены
# (скрипт scripts/cterm-arch.sh; правила - SPEC 3.2).
arch:
	@sh scripts/cterm-arch.sh

# cross - кросс-сборка (SPEC X): Windows без cgo собирается целиком;
# darwin без cgo - только пакеты без Fyne (GUI на macOS требует cgo+SDK).
# Полноценная GUI-сборка под Windows требует cgo/mingw (+ConPTY), под
# macOS - SDK; это проверяется на стендах (CT-0013).
CROSS_NOCGO_PKGS = ./pkg/vt ./version ./pkg/confdoc ./pkg/genconf \
	./pkg/yconf ./pkg/duration ./pkg/atomicwrite ./pkg/expandhome \
	./pkg/flagoptional ./pkg/proc ./pkg/tabtitle ./manual

# windows-gui - GUI-сборка под Windows кросс-компиляцией (cgo + mingw).
# ConPTY пока не реализован (SPEC X3): приложение собирается, но сеанс
# терминала на Windows не открывается - проверка на стенде.
windows-gui:
	@command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1 || { \
		echo "error: need x86_64-w64-mingw32-gcc (mingw-w64)" >&2; exit 1; }
	@mkdir -p bin
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
		CC=x86_64-w64-mingw32-gcc $(GO) build -tags gui \
		-ldflags "$(LDFLAGS)" -o bin/cterm.exe ./cmd/cterm
	@ls -lh bin/cterm.exe | awk '{print ">>> bin/cterm.exe size:", $$5}'

cross:
	@echo ">>> cross-build: windows (nocgo, all packages)"
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 $(GO) build ./...
	@echo ">>> cross-build: darwin (nocgo, non-Fyne packages)"
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(CROSS_NOCGO_PKGS)
	@echo ">>> cross-build: linux armv7 (nocgo, non-Fyne packages)"
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 $(GO) build $(CROSS_NOCGO_PKGS)

# ci - то, что должен проходить каждый коммит (локально и в CI):
# сборка, vet, страж зависимостей, тесты и GUI-тесты.
# GUI-тесты требуют дисплея: в CI - через xvfb-run (см. .github/workflows).
ci: build build-gui vet arch test test-gui test-aurora

build-gui:
	CGO_ENABLED=1 $(GO) build -tags "$(TAGS)" ./...

# check - статические проверки, страж зависимостей и документация.
# Хуки коммита и размера push (ai-rnd §5.11, §5.12.1): опция, ставятся явно.
.PHONY: hooks audit
hooks:
	@chmod +x templates/githooks/*
	@git config core.hooksPath templates/githooks
	@echo "hooks: core.hooksPath=templates/githooks"

# Аудит по комплекту ai-rnd: отчёт и JSON (SKIP без комплекта).
AI_RND ?= $(HOME)/work/ai-rnd
audit:
	@if [ ! -x "$(AI_RND)/tools/ai-rnd-check.sh" ]; then \
	  echo "audit: SKIP — нет $(AI_RND)/tools/ai-rnd-check.sh (AI_RND=...)"; exit 0; fi
	@mkdir -p dist/audit
	@"$(AI_RND)/tools/ai-rnd-check.sh" --report dist/audit/report.md --json . > dist/audit/report.json
	@echo "audit: dist/audit/report.md"

check: fmt simplify vet arch index-test confdocs-check readme-check api-check trace-check check-external sast-gate docs-check process-check backlog-check lessons-check doc-ids-check idea-check features-check code-docrefs

# Реестр внешних модулей (REGULATION §2.10).
check-external:
	@./scripts/check-external.sh

code-docrefs:
	@./scripts/code-docrefs.sh

sast:
	@$(MAKE) --no-print-directory sast-gate

sast-gate:
	@bash scripts/sast-gate.sh

sast-update:
	@bash scripts/sast-gate.sh --update

docs-check:
	@sh scripts/check-docs.sh

metrics:
	@bash scripts/quality-metrics.sh

api-check:
	@bash scripts/api-snapshot.sh

api-write:
	@bash scripts/api-snapshot.sh --write

trace:
	@bash scripts/trace.sh --write

trace-check:
	@bash scripts/trace.sh

build:
	@mkdir -p bin
	CGO_ENABLED=1 $(GO) build -tags "$(TAGS)" -mod=mod \
		-ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/cterm
	@ls -lh $(BIN) | awk '{print ">>> $(BIN) size:", $$5}'
	@echo ">>> built: $(BIN) ($(VERSION))"

build-patched:
	@mkdir -p bin
	sh scripts/build-cterm.sh -o $(BIN)
	@ls -lh $(BIN) | awk '{print ">>> $(BIN) size:", $$5}'
	@echo ">>> built with patched Fyne: $(BIN)"

run: build
	./$(BIN)

demo:
	$(GO) run -tags "$(TAGS)" ./cmd/cterm-demo

test:
	$(GO) test ./...

test-gui:
	$(GO) test -tags "$(TAGS)" -timeout $(TEST_TIMEOUT) ./...

# harness - e2e-стенды окна (harness/*.sh): каждый поднимает СВОЙ Xvfb и
# снимает только свои процессы по PID (AGENTS.md). Сначала собирается
# $(BIN); полный набор - harness-full.
harness: build
	@FULL_STRESS=0 FULL_HIDPI=0 CTERM_BIN=$(CURDIR)/$(BIN) \
		bash harness/full.sh

# harness-full - то же плюс HiDPI (FYNE_SCALE=1.4) и стресс на тяжёлом
# выводе: долго (10-15 минут), запускать отдельно.
harness-full: build
	@CTERM_BIN=$(CURDIR)/$(BIN) bash harness/full.sh

# harness-list - перечень стендов: имя и первая фраза их заголовка.
harness-list:
	@for f in harness/*.sh; do \
		[ "$$f" = "harness/full.sh" ] && continue; \
		name="$${f#harness/}"; \
		desc="$$(awk 'NR > 1 { \
			if ($$0 !~ /^#/) exit; \
			sub(/^#+ */, ""); \
			sub(/^harness\/[a-z-]+\.sh *[-—]* */, ""); \
			if (length($$0) == 0) next; \
			out = (length(out) > 0 ? out " " : "") $$0; \
			if ($$0 ~ /\.$$/) exit; \
		} END { print out }' "$$f")"; \
		printf '  %-24s %s\n' "$$name" "$$desc"; \
	done

# test-race - гонки в НЕ-GUI пакетах; последовательно (-p 1), чтобы не
# упираться в память, и с явным таймаутом (TEST_TIMEOUT).
# GUI-пакеты под -race - отдельной целью test-race-gui (нужен Xvfb).
test-race:
	$(GO) test -race -count=1 -p 1 -timeout $(TEST_TIMEOUT) $(RACE_PKGS)

test-race-gui:
	$(GO) test -race -count=1 -p 1 -timeout $(TEST_TIMEOUT) -tags "$(TAGS)" \
		$(FYNE_PKGS)

cover:
	$(GO) test -tags "$(TAGS)" -count=1 -cover -coverprofile=$(COVER_FILE) ./...
	@echo ">>> TOTAL coverage:"
	@$(GO) tool cover -func=$(COVER_FILE) | tail -n 1
	@$(GO) tool cover -html=$(COVER_FILE) -o $(COVER_HTML)
	@echo ">>> $(COVER_HTML)"

fmt:
	$(GO) fmt ./...

simplify:
	gofmt -l -w -s .

vet:
	$(GO) vet ./...
	$(GO) vet -tags "$(TAGS)" ./...

# index - индекс кода и документации для агентов (tools/ctermidx):
# кэш вне git, карты doc/ai/index/{PACKAGES,DOCS}.txt - в git.
index:
	@$(GO) run ./tools/ctermidx index

index-test:
	@$(GO) test ./tools/ctermidx

# confdocs - генерация комментариев ключей YAML из doc-комментариев полей
# структур конфигурации (pkg/confdoc/docs_gen.go). Генератор - по образцу
# проекта-предшественника (tools/yamldocs).
CONFDOC_DIRS = ./
CONFDOC_OUT  = pkg/confdoc/docs_gen.go

confdocs:
	@echo ">>> generate YAML key comments ($(CONFDOC_OUT))"
	@$(GO) run ./tools/yamldocs -out $(CONFDOC_OUT) -var Docs \
		$(CONFDOC_DIRS) > $(CONFDOC_OUT).tmp && mv $(CONFDOC_OUT).tmp $(CONFDOC_OUT)

confdocs-check:
	@echo ">>> check generated YAML key comments"
	@$(GO) run ./tools/yamldocs -out $(CONFDOC_OUT) -var Docs -check \
		$(CONFDOC_DIRS)

test-confdocs:
	$(GO) test ./tools/yamldocs ./pkg/confdoc

# README пакетов из go doc (REGULATION §2.8, ai-rnd D-20):
#   README.md  — ai-rnd/tools/godocmd;
#   README.txt — ai-rnd/tools/readme-txt.sh (`go doc -all`).
# Исключения и build-теги пакетов — godocmd.conf; свежесть — readme-check.
AI_RND  ?= $(HOME)/work/ai-rnd
GODOCMD ?= $(AI_RND)/bin/godocmd
READMES ?= $(AI_RND)/tools/readme-txt.sh

readme:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@$(GODOCMD) -all -outdir . -links relative
	@bash "$(READMES)" .

readme-check:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@$(GODOCMD) -all -outdir . -links relative -check
	@bash "$(READMES)" --check .

# doc - README пакетов + руководство (TXT/ODT/PDF, RU/EN).
# Генерируемые PDF/ODT/TXT лежат в doc/manual/dist/ и в git не попадают.
doc: readme
	@sh scripts/build-docs.sh --no-manual

man:
	@echo ">>> man pages: doc/man/*"
	@for f in doc/man/*.1 doc/man/*.5 doc/man/*.8; do \
		[ -f "$$f" ] || continue; \
		if command -v mandoc >/dev/null 2>&1; then \
			mandoc -T lint "$$f" || exit 1; \
		elif command -v man >/dev/null 2>&1; then \
			MANWIDTH=78 man --warnings -l "$$f" >/dev/null 2>&1 || true; \
		fi; \
		echo "ok $$f"; \
	done

# manual - только руководство (TXT/ODT/PDF, RU/EN) без README пакетов.
manual:
	@sh scripts/build-manual.sh --out $(MANUAL_OUT)

# install - минимальная установка: бинарник, desktop-пункт, иконка и
# man-страницы. Руководство и прочие документы ставятся отдельно (make manual
# / make doc), чтобы установка не зависела от pandoc/LaTeX.
#
# Сборки здесь НЕТ намеренно: install только копирует уже собранный $(BIN).
# Так `sudo make install` не собирает проект от root (root-овые bin/,
# кэш go и файлы репозитория). Сначала - `make build` от пользователя,
# затем `sudo make install`; без root: `make install PREFIX=$HOME/.local`.
#
# Пункт меню берётся из $(DESKTOP_ENTRY) с подстановкой @BINDIR@ = $(PREFIX)/bin
# и @ICON@ = $(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png: абсолютные
# пути в Exec/TryExec/Icon. Рабочие столы скрывают пункт, если TryExec не
# найден (ярлык «пропадал» с лаунчером Aurora на десктопе), поэтому путь
# обязан указывать на установленный бинарник. Строка Path=@HOME@ из
# системного пункта удаляется: у каждого пользователя свой домашний каталог.
#
# Ярлык на рабочем столе ставится в $(DESKTOP_DIR); пусто - вычисляется:
# при sudo - ~/Desktop пользователя $SUDO_USER (иначе ~/Desktop вызывающего).
# Скрипт подставляет Path=домашний каталог (иначе folder-view запускает
# терминал в каталоге рабочего стола) и абсолютный Icon= к установленному PNG.
# Пакетная установка (DESTDIR) чужой домашний каталог не трогает.
install:
	@test -x $(BIN) || { \
		echo "error: $(BIN) not found - run 'make build' first" >&2; \
		exit 1; }
	@echo ">>> install: $(DESTDIR)$(PREFIX)"
	install -d $(DESTDIR)$(PREFIX)/bin
	install -m 0755 $(BIN) $(DESTDIR)$(PREFIX)/bin/cterm
	install -d $(DESTDIR)$(PREFIX)/share/applications
	@bindir_esc=$$(printf '%s' '$(PREFIX)/bin' | sed 's/[\\&|]/\\&/g; s/%/%%/g'); \
	icon_esc=$$(printf '%s' '$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png' | sed 's/[\\&|]/\\&/g; s/%/%%/g'); \
	sed -e "s|@BINDIR@|$$bindir_esc|g" \
		-e "s|@ICON@|$$icon_esc|g" \
		-e '/^Path=@HOME@$$/d' \
		"$(DESKTOP_ENTRY)" > "$(DESTDIR)$(PREFIX)/share/applications/cterm.desktop"
	chmod 0644 $(DESTDIR)$(PREFIX)/share/applications/cterm.desktop
	install -d $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps
	install -m 0644 deploy/cterm.svg $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/cterm.svg
	install -d $(DESTDIR)$(PREFIX)/share/icons/hicolor/256x256/apps
	install -m 0644 deploy/cterm.png $(DESTDIR)$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png
	install -d $(DESTDIR)$(PREFIX)/share/man/man1 $(DESTDIR)$(PREFIX)/share/man/man5
	install -m 0644 doc/man/cterm.1 $(DESTDIR)$(PREFIX)/share/man/man1/
	install -m 0644 doc/man/cterm.yaml.5 $(DESTDIR)$(PREFIX)/share/man/man5/
	@if [ -z "$(DESTDIR)" ] && command -v update-desktop-database >/dev/null 2>&1; \
	then update-desktop-database $(PREFIX)/share/applications >/dev/null 2>&1 || true; fi
	@if [ -z "$(DESTDIR)" ] && command -v gtk-update-icon-cache >/dev/null 2>&1; \
	then gtk-update-icon-cache -f -t $(PREFIX)/share/icons/hicolor >/dev/null 2>&1 || true; fi
	@sh scripts/install-desktop-icon.sh "$(DESKTOP_ENTRY)" "$(PREFIX)/bin" \
		"$(DESKTOP_DIR)" "$(DESTDIR)" "$(SUDO_USER)" \
		"$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png"
	@echo ">>> done"

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/cterm
	rm -f $(DESTDIR)$(PREFIX)/share/applications/cterm.desktop
	rm -f $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/cterm.svg
	rm -f $(DESTDIR)$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png
	rm -f $(DESTDIR)$(PREFIX)/share/man/man1/cterm.1
	rm -f $(DESTDIR)$(PREFIX)/share/man/man5/cterm.yaml.5
	@sh scripts/install-desktop-icon.sh --remove "" "" \
		"$(DESKTOP_DIR)" "$(DESTDIR)" "$(SUDO_USER)" \
		"$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png"
aurora:
	@if [ ! -x aurora/build.sh ]; then \
		echo "error: aurora/build.sh not found" >&2; exit 1; \
	fi
	@if [ ! -d "$${AURORA_ROOT:-/home/opt}" ]; then \
		echo "error: Aurora OS stand not found ($${AURORA_ROOT:-/home/opt})" >&2; \
		echo "       set AURORA_ROOT and AURORA_GO, see aurora/env.sh;" >&2; \
		echo "       RPM build: aurora/rpm/build-rpm.sh" >&2; \
		exit 1; \
	fi
	cd aurora && ./build.sh -o "$(CURDIR)/$(BIN)" "$(CURDIR)/cmd/cterm"

# aurora-rpm - собрать RPM на планшете (NS220): исходники передаются по rsync,
# сборка и rpmbuild — на устройстве (стенд /home/opt), готовый RPM — в dist/.
# Переменные: AURORA_HOST, AURORA_PASS, AURORA_DIR, AURORA_VER, AURORA_SYNC.
aurora-rpm:
	aurora/rpm/aurora-rpm.sh build "$(AURORA_VER)"

# aurora-rpm-install - установить RPM на планшет: аргумент AURORA_RPM (путь),
# иначе — самый свежий dist/cterm-*.rpm. AURORA_RESTART=1 — перезапустить.
aurora-rpm-install aurora-install-rpm:
	aurora/rpm/aurora-rpm.sh install "$(AURORA_RPM)"

# test-aurora - контрактные тесты сборочно-установочных скриптов Aurora
# (планшет не нужен: ssh/scp/rsync подменяются заглушками).
test-aurora:
	aurora/rpm/aurora-rpm_test.sh
	aurora/rpm/cterm-launcher_test.sh

clean:
	rm -rf bin $(MANUAL_OUT)
	rm -f $(COVER_FILE) $(COVER_HTML) test-cover.html
	rm -rf logs log

distclean: clean
	rm -f README.txt README.md
	$(GO) clean -cache -testcache 2>/dev/null || true

MSG ?= chore(auto): автоматические/механические правки

commit-local:
	git add -A
	git commit -m "$(MSG)"

commit: commit-local
	git push

# Справка для первой реплики агента (ai-rnd §5.1): TODO, долг, планы,
# аудиты, ADR; порядок работ — §5.14b.
.PHONY: brief backlog-check lessons-check doc-ids-check doc-ids-fix doc-ids-suggest
brief:
	@bash scripts/brief.sh .

# ai-rnd 0.0.2: процессы и гейты (без комплекта — SKIP)
AI_RND ?= $(HOME)/work/ai-rnd
PLAN_SINCE ?= 15

process-check: change-check plan-check decisions evidence-check debt-check debt-selftest backlog-check lessons-check doc-ids-check changelog-check qa-check idea-check audit-check secdev-check safe-go-scan

safe-go-scan: ## детекторы безопасного Go (research 0018)
	@python3 scripts/safe-go-scan.py --root . --gate --baseline=doc/ai/quality/SAFE-GO-BASELINE.tsv

change-check: ## пакеты изменения SPEC
	@if [ -f "$(AI_RND)/tools/change_check.py" ]; then \
	  python3 "$(AI_RND)/tools/change_check.py" --check --root .; \
	else echo "change-check: SKIP (no ai-rnd)"; fi

plan-check: ## DoR, волны и findings новых планов
	@if [ -f "$(AI_RND)/tools/plan_check.py" ]; then \
	  python3 "$(AI_RND)/tools/plan_check.py" --check --since $(PLAN_SINCE) --root .; \
	else echo "plan-check: SKIP (no ai-rnd)"; fi

decisions: ## очередь решений класса B
	@if [ -f "$(AI_RND)/tools/decision_queue.py" ]; then \
	  python3 "$(AI_RND)/tools/decision_queue.py" --brief --root .; \
	else echo "decisions: SKIP (no ai-rnd)"; fi

evidence-check: ## пакет доказательств и STALE
	@if [ -f "$(AI_RND)/tools/evidence.py" ]; then \
	  python3 "$(AI_RND)/tools/evidence.py" check --root .; \
	else echo "evidence-check: SKIP (no ai-rnd)"; fi

qa-check: ## протоколы qa/: обязательные поля (QA-01)
	@if [ -d doc/ai/qa ] && [ -f "$(AI_RND)/tools/protocol_check.py" ]; then \
	  python3 "$(AI_RND)/tools/protocol_check.py" --check --root .; \
	else echo "qa-check: SKIP (no qa/ai-rnd)"; fi

idea-check: ## IDEA↔SPEC: принципы, карта, отпечаток PDF
	@if [ -f IDEA.md ]; then \
		if [ -f "$(AI_RND)/tools/idea_check.py" ]; then \
			python3 "$(AI_RND)/tools/idea_check.py" --check --root .; \
		else echo "idea-check: FAIL: нет $(AI_RND)/tools/idea_check.py"; exit 1; fi; \
	else echo "idea-check: SKIP (no root IDEA.md)"; fi

debt-check: ## реестр техдолга: формат, статусы, сводка, красный флаг (SPEC-T)
	@if [ -f "$(AI_RND)/tools/debt_check.py" ]; then \
	  python3 "$(AI_RND)/tools/debt_check.py" --check --root .; \
	else echo "debt-check: FAIL: нет $(AI_RND)/tools/debt_check.py"; exit 1; fi

debt-selftest: ## негативная фикстура гейта техдолга (AC-DEBT-02)
	@bash tests/debt-gate.sh

backlog-check: ## реестр backlog: поля, статусы, сводка, индекс
	@python3 scripts/backlog_check.py --check --root .

lessons-check: ## реестр уроков doc/ai/lessons: поля, статусы, сводка, индекс
	@python3 scripts/lessons_check.py --check --root .
	@python3 scripts/lessons_check.py --self-test

doc-ids-check: ## строгие ID документов doc/ai (PREFIX-NNNN)
	@python3 scripts/doc_ids.py --check --root . --baseline doc/ai/quality/DOC-IDS.tsv

doc-ids-fix: ## автофикс однозначных ссылок ID (ручная)
	@python3 scripts/doc_ids.py --fix --root .

doc-ids-suggest: ## подозрительные голые номера без префикса
	@python3 scripts/doc_ids.py --suggest --root .

audit-check: ## процесс внешнего аудита и дефектов (REGULATION §5.16)
	@python3 scripts/audit-check.py

secdev-check: ## требования безопасной разработки (REGULATION §6.9)
	@python3 scripts/secdev-check.py

idea-pdf: ## IDEA.md -> IDEA.pdf (производный артефакт)
	@if [ -f IDEA.md ]; then \
		if [ -f "$(AI_RND)/tools/build_features.py" ]; then \
			python3 "$(AI_RND)/tools/build_features.py" --profile idea \
				--root $(CURDIR) \
				--src $(CURDIR)/IDEA.md --out $(CURDIR)/IDEA.pdf; \
		else echo "idea-pdf: FAIL: нет $(AI_RND)/tools/build_features.py"; exit 1; fi; \
	else echo "idea-pdf: SKIP (no root IDEA.md)"; fi

features-pdf: ## FEATURES.md -> FEATURES.pdf (производный артефакт, REQ-DOC-003)
	@if [ -f FEATURES.md ]; then \
		if [ -f "$(AI_RND)/tools/build_features.py" ]; then \
			python3 "$(AI_RND)/tools/build_features.py" --profile features \
				--root $(CURDIR) \
				--src $(CURDIR)/FEATURES.md --out $(CURDIR)/FEATURES.pdf; \
		else echo "features-pdf: FAIL: нет $(AI_RND)/tools/build_features.py"; exit 1; fi; \
	else echo "features-pdf: SKIP (no FEATURES.md)"; fi

features-check: ## FEATURES.pdf: свежесть (отпечаток + версия, REQ-DOC-003)
	@if [ -f FEATURES.md ]; then \
		python3 scripts/features-check.py --root .; \
	else echo "features-check: SKIP (no FEATURES.md)"; fi

changelog-check: ## CHANGELOG.md: новые записи сверху (CL-01)
	@if [ -f CHANGELOG.md ] && [ -f "$(AI_RND)/tools/check_changelog_order.py" ]; then \
	  python3 "$(AI_RND)/tools/check_changelog_order.py" --check CHANGELOG.md; \
	else echo "changelog-check: SKIP (no CHANGELOG/ai-rnd)"; fi
