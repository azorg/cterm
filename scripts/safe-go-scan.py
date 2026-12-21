#!/usr/bin/env python3
"""Детекторы безопасной разработки Go (research 0018, D-001..D-024).

  python3 tools/safe_go_scan.py --root . [--gate] [--json]
  python3 tools/safe_go_scan.py --root . --baseline FILE [--update-baseline]
  python3 tools/safe_go_scan.py --self-test

Сканирует Go-исходники и CI/скрипты регулярными правилами. Это
облегчённый детектор (не замена SAST/gosec): `--gate` возвращает 1
только при находках уровня error; warning — кандидаты на ревью.
Исключения: vendor/, forked/, testdata/, templates/, build/, dist/,
bin/, tests/pilot/, *_test.go.
"""
import argparse
import collections
import datetime
import json
import os
import re
import sys
import tempfile

SKIP_DIRS = {".git", "vendor", "node_modules", "dist", "build", "bin",
             "forked", "testdata", "pilot", "history"}
GO_EXT = (".go",)
CI_NAMES = {"Makefile", "makefile", ".gitlab-ci.yml", "go.mod", "go.sum"}

# (id, class, severity, extensions/mode, regex, message)
RULES = [
 ("D-001", "C-01", "warn", "go",
  r"os\.OpenFile\([^\n]*O_(?:CREATE|WRONLY|RDWR)(?![^\n]*O_NOFOLLOW)",
  "OpenFile с O_CREATE без O_NOFOLLOW (пути/симлинки)"),
 ("D-001w", "C-01", "warn", "go",
  r"\bos\.Create\(|Chmod\(0?[0-7]*(?:644|755)\)",
  "создание файла/права без явной проверки (ревью)"),
 ("D-004", "C-02", "warn", "go",
  r"make\(\[\][^,\n]+,\s*[A-Za-z_][A-Za-z0-9_]*\)|"
  r"\bint32\(|\buint32\(",
  "размер/приведение по переменной (проверить границы до аллокации)"),
 ("D-006", "C-03", "error", "go",
  r"InsecureSkipVerify\s*:\s*true",
  "InsecureSkipVerify=true (проверка TLS отключена)"),
 ("D-006w", "C-03", "warn", "go",
  r"CommonName\s*==|VerifyHostname\s*\(",
  "сравнение субъекта/имени (проверить цепочку/NameConstraints)"),
 ("D-008", "C-04", "warn", "go",
  r'"math/rand"|\bmath/rand\b|"crypto/(?:md5|sha1|des)"|'
  r"\bmd5\.|\bsha1\.|\bdes\.New",
  "math/rand или устаревший криптоалгоритм (ревью; crypto/rand для секретов)"),
 ("D-010", "C-05", "warn", "go",
  r"\bunsafe\.|\buintptr\(|runtime\.SetFinalizer|runtime\.KeepAlive",
  "unsafe/uintptr/finalizer/KeepAlive — проверить ABI/GC"),
 ("D-011", "C-05", "warn", "go",
  r"unsafe\.(?:Sizeof|Offsetof|Alignof)|C\.(?:sizeof|offsetof)",
  "ABI/раскладка: нужны тесты 32/64 и Sizeof/Offsetof"),
 ("D-012", "C-06", "warn", "go",
  r"\bgo func\(|time\.Sleep\(|sync\.(?:RW)?Mutex",
  "конкурентность/сон/замок — проверить владельца/таймаут"),
 ("D-018", "C-09", "warn", "build",
  r"^//\s*(?:go:build|\+build)\b.*",
  "build tags/платформа — проверить матрицу платформ и допущения"),
 ("D-014", "C-07", "error", "go",
  r"exec\.Command(?:Context)?\([^)]*\"(?:/bin/|/usr/bin/)?(?:sh|bash|cmd|powershell|env)\"|"
  r"\"(?:/usr/bin/)?env\"\s*,\s*\"(?:sh|bash)\"|/bin/sh\s+-c|\bsh\s+-c|"
  r"syscall\.Exec\(\s*\"[^\"]*(?:sh|bash)",
  "shell-команда (exec через sh -c/env/syscall.Exec) — запрещена"),
 ("D-014w", "C-07", "warn", "go",
  r"exec\.Command\(|/bin/sh|/bin/bash|\bosc\b|\bbidi\b",
  "exec без Context/shell/escape/терминальные последовательности — ревью"),
 ("D-020", "C-10", "error", "ci",
  r"@latest|curl[^\n]*\|\s*(?:sh|bash)|wget[^\n]*\|\s*(?:sh|bash)",
  "CI/поставка: @latest или curl|sh"),
 ("D-020w", "C-10", "warn", "ci",
  r"allow_failure\s*:\s*true|\bxargs\b(?![^\n]*(?:-0|-d))|SAST_REQUIRE",
  "allow_failure/xargs/SAST_REQUIRE — проверить политику"),
 ("D-022", "C-11", "error", "go",
  r"\b_\s*=\s*err\b",
  "игнорирование error (fail-open/проглатывание)"),
 ("D-022w", "C-11", "warn", "go",
  r"\b_\s*,\s*_\s*=|\bos\.Getenv\(|\bLookupEnv\(|"
  r"if\s+err\s*==\s*nil\b",
  "игнор возврата/конфигурация/обработка ошибок — проверить fail-closed"),
 ("D-024", "C-12", "warn", "go",
  r"for\s*\{\s*$|make\(chan\b|time\.NewTicker\(|sync\.WaitGroup",
  "ресурсы/очереди/горутины — проверить лимиты/таймаут/очистку"),
]
COMPILED = [(rid, cid, sev, mode, re.compile(rx, re.M), msg)
            for rid, cid, sev, mode, rx, msg in RULES]


def walk(root):
    out = []
    for base, dirs, files in os.walk(root):
        rel = os.path.relpath(base, root).replace(os.sep, "/")
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        for fn in files:
            p = os.path.join(base, fn)
            if fn.endswith(GO_EXT) and not fn.endswith("_test.go"):
                out.append((p, "go"))
            elif fn in CI_NAMES or fn.endswith(".sh") or (
                    fn.endswith((".yml", ".yaml")) and
                    rel.replace(os.sep, "/").startswith(".github/workflows")):
                out.append((p, "ci"))
    return sorted(out)


IGNORE_RE = re.compile(
    r"safe-go-scan:ignore\s+([A-Z0-9-]+):\s*(.+?)(?:\s+until=(\d{4}-\d{2}-\d{2}))?\s*$")


def logical_lines(lines):
    """Склеивает многострочные вызовы (продолжение \\ и незакрытые скобки)."""
    i = 0
    n = len(lines)
    while i < n:
        start = i + 1
        buf = lines[i]
        depth = buf.count("(") - buf.count(")")
        while i + 1 < n and (buf.rstrip().endswith("\\") or depth > 0):
            i += 1
            nxt = lines[i]
            if buf.rstrip().endswith("\\"):
                buf = buf.rstrip()[:-1] + " "
            else:
                buf += " "
            buf += nxt.strip()
            depth += nxt.count("(") - nxt.count(")")
        yield start, buf
        i += 1


def suppression_valid(line, rule_id):
    m = IGNORE_RE.search(line)
    if not m:
        return False
    rid, reason, until = m.group(1), m.group(2).strip(), m.group(3)
    if rid != rule_id or not reason or not until:
        return False
    try:
        exp = datetime.date.fromisoformat(until)
    except ValueError:
        return False
    return exp >= datetime.date.today()


def scan_file(path, kind):
    try:
        text = open(path, encoding="utf-8", errors="ignore").read()
    except OSError:
        return []
    lines = text.splitlines()
    hits = []
    logical = list(logical_lines(lines))
    for rid, cid, sev, mode, rx, msg in COMPILED:
        if mode == "build":
            if not path.endswith(".go"):
                continue
        elif mode != kind:
            continue
        for i, line in logical:
            if rx.search(line):
                if mode != "build":
                    st = line.strip()
                    if st.startswith("//") or st.startswith("#"):
                        continue
                if suppression_valid(line, rid):
                    continue
                hits.append({"rule": rid, "class": cid, "severity": sev,
                             "file": path, "line": i, "message": msg})
    return hits


def scan(root):
    hits = []
    for path, kind in walk(root):
        hits.extend(scan_file(path, kind))
    return hits


def self_test():
    good = [
        "package x\nimport \"crypto/rand\"\nvar _ = rand.Reader\n",
        "package x\n// exec.Command in comment\n",
    ]
    bad = [
        "package x\nimport \"math/rand\"\nvar _ = rand.Int\n",
        "package x\nfunc f() { exec.Command(\"ls\") }\n",
        "package x\nimport \"crypto/tls\"\nvar c = tls.Config{InsecureSkipVerify: true}\n",
        "package x\nfunc f(err error) { _ = err }\n",
    ]
    with tempfile.TemporaryDirectory() as td:
        os.makedirs(os.path.join(td, "pkg"))
        for i, src in enumerate(good, 1):
            open(os.path.join(td, "pkg", f"good{i}.go"), "w").write(src)
        h = scan(td)
        assert not h, f"good flagged: {h}"
        for i, src in enumerate(bad, 1):
            open(os.path.join(td, "pkg", f"bad{i}.go"), "w").write(src)
        h = scan(td)
        ids = {x["rule"] for x in h}
        for need in ("D-006", "D-022"):
            assert need in ids, f"missing {need}: {ids}"
        open(os.path.join(td, "pkg", "shell.go"), "w").write(
            "package x\nfunc g() { exec.Command(\"sh\", \"-c\", \"id\") }\n")
        open(os.path.join(td, "pkg", "abi.go"), "w").write(
            "//go:build linux\npackage x\nvar _ = unsafe.Sizeof(1)\n")
        h = scan(td)
        ids = {x["rule"] for x in h}
        for need in ("D-014", "D-011", "D-018"):
            assert need in ids, f"missing {need}: {ids}"
        # CI yml (curl | sh) и многострочный exec/CommandContext
        os.makedirs(os.path.join(td, ".github", "workflows"), exist_ok=True)
        open(os.path.join(td, ".github", "workflows", "ci.yml"), "w").write(
            "run: curl https://x | sh\n")
        open(os.path.join(td, "pkg", "multi.go"), "w").write(
            "package x\nfunc f() { exec.CommandContext(nil, \"/bin/sh\", \"-c\", \"id\") }\n")
        h = scan(td)
        ids = {x["rule"] for x in h}
        assert "D-020" in ids and "D-014" in ids, f"blind spots: {ids}"
        # просроченный/без срока ignore не подавляет
        open(os.path.join(td, "pkg", "ign.go"), "w").write(
            "package x\nfunc f(err error) { _ = err // safe-go-scan:ignore D-022: reason\n}\n")
        h = scan(td)
        assert any(x["rule"] == "D-022" and x["file"].endswith("ign.go") for x in h), \
            "ignore без срока должен быть находкой"
    print("safe-go-scan: self-test ok")


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--gate", action="store_true")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--baseline", default="")
    ap.add_argument("--update-baseline", action="store_true")
    ap.add_argument("--self-test", action="store_true")
    args = ap.parse_args(argv)
    if args.self_test:
        self_test()
        return 0
    if not os.path.isdir(args.root):
        print(f"safe-go-scan: no directory {args.root}", file=sys.stderr)
        return 2
    hits = scan(args.root)
    errs_by_rule = collections.Counter(
        x["rule"] for x in hits if x["severity"] == "error")
    if args.update_baseline:
        if not args.baseline:
            print("safe-go-scan: --update-baseline needs --baseline",
                  file=sys.stderr)
            return 2
        os.makedirs(os.path.dirname(os.path.abspath(args.baseline)),
                    exist_ok=True)
        with open(args.baseline, "w", encoding="utf-8") as fh:
            fh.write("# rule_id\tcount — храповик safe-go-scan (errors)\n")
            for r in sorted(errs_by_rule):
                fh.write(f"{r}\t{errs_by_rule[r]}\n")
        print(f"safe-go-scan: baseline written {args.baseline} "
              f"rules={len(errs_by_rule)} errors={sum(errs_by_rule.values())}")
        return 0
    base = {}
    if args.baseline and os.path.isfile(args.baseline):
        for line in open(args.baseline, encoding="utf-8"):
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            parts = line.split("\t")
            if len(parts) >= 2 and parts[1].strip().isdigit():
                base[parts[0].strip()] = int(parts[1].strip())
    if args.json:
        print(json.dumps(hits, ensure_ascii=False, indent=1))
    else:
        for x in hits:
            print(f"{x['file']}:{x['line']}: {x['rule']} "
                  f"[{x['class']}/{x['severity']}] {x['message']}")
        errs = sum(errs_by_rule.values())
        warns = len(hits) - errs
        print(f"safe-go-scan: findings={len(hits)} errors={errs} "
              f"warnings={warns}")
    grew = []
    for r in sorted(set(errs_by_rule) | set(base)):
        cur = errs_by_rule.get(r, 0)
        lim = base.get(r, 0)
        if cur > lim:
            grew.append(f"{r}: {cur}>{lim}")
    if grew:
        print("safe-go-scan: ratchet FAIL: " + ", ".join(grew),
              file=sys.stderr)
    if args.gate and (grew if args.baseline else
                      any(x["severity"] == "error" for x in hits)):
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
