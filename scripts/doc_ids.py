#!/usr/bin/env python3
"""Гейт строгих ID документов doc/ai и миграция ссылок (PLAN-0022).

Каждая ссылка/упоминание документа `doc/ai` обязана содержать префикс
класса и номер: `BUG-0167`, `PLAN-0021`, `RS-0016`, `DEPT-0008`,
`BL-0003`, `QA-0104`, `ADR-0083`, `AUDIT-0005`. Словесные формы
(«план 0007», «дефект 0003», «исследование 0018»), голое `NNNN` как
ссылка и legacy-префиксы (`TD-`, `RSCH-`, `RESEARCH-`, `AUD-`)
запрещены. Коды гейтов/детекторов (`QA-01`, `BUG-03`, `DB-01`) — не ID
документов: 2–3 цифры, различаются шириной.

Использование:
  python3 tools/doc_ids.py [--check | --fix [--dry-run] | --suggest]
                           [--baseline PATH] [--write-baseline PATH]
                           [--self-test] [--root PATH]

Коды находок:
  ID-01 нестрогая ссылка (слово+номер, метка без префикса, голый номер)
  ID-02 legacy-префикс (TD-, RSCH-, RESEARCH-, AUD-)
  ID-03 подозрительное (голый NNNN = документ одной категории)
  ID-04 неизвестный/конфликтующий префикс или реестр
  ID-05 несоответствие файла и заголовка/ID, номер 10000

Выход: 0 — чисто, 1 — находки, 2 — ошибка.
"""
import argparse
import os
import re
import sys

ROOT_DEFAULT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SKIP_DIRS = {".git", "dist", "build", "bin", "vendor", "node_modules",
             "third_party", "__pycache__", ".cache", ".playwright-mcp",
             "tests"}
SKIP_PREFIXES = ("tests/pilot/", "eval/etalons/",
                 "doc/ai/research/artifacts/", "doc/ai/index/",
                 ".tmp-stand/")
SCAN_DIRS = ("doc/ai", "doc/SPEC", "patterns", "checklists", "templates",
             "skills", "playbooks", "pilot")
SCAN_FILES = ("REGULATION.md", "AGENTS.md", "README.md", "FAQ.md",
              "AGENT-LOG.md", "COMPARISON.md", "NORMS.md", "FEATURES.md",
              "IDEA.md", "PLAN.md", "TODO.md", "ABBREVIATIONS.md",
              "ChangeLog", "CONTRIBUTING.md", "SECURITY.md",
              "CHANGELOG.md")

# Канонический префикс по ключевому слову (ID-01 / --fix).
WORD_PREFIX = {
    "план": "PLAN", "плана": "PLAN", "плану": "PLAN", "планом": "PLAN",
    "плане": "PLAN", "планов": "PLAN", "планы": "PLAN", "планам": "PLAN",
    "планами": "PLAN", "планах": "PLAN", "plan": "PLAN",
    "дефект": "BUG", "дефекта": "BUG", "дефектов": "BUG", "дефекты": "BUG",
    "дефекту": "BUG", "дефектам": "BUG", "дефектом": "BUG", "дефекте": "BUG",
    "дефектах": "BUG", "дефектами": "BUG", "баг": "BUG", "бага": "BUG",
    "багов": "BUG", "баги": "BUG", "багом": "BUG", "багу": "BUG",
    "багам": "BUG", "баге": "BUG", "багах": "BUG", "багами": "BUG",
    "bug": "BUG",
    "исследование": "RS", "исследования": "RS", "исследований": "RS",
    "исследованию": "RS", "исследованиям": "RS", "исследованием": "RS",
    "исследованиях": "RS", "исследованиями": "RS", "research": "RS",
    "протокол": "QA", "протокола": "QA", "протоколов": "QA",
    "протоколы": "QA", "протоколом": "QA", "протоколе": "QA",
    "протоколам": "QA", "protocol": "QA",
    "аудит": "AUDIT", "аудита": "AUDIT", "аудитов": "AUDIT",
    "аудиты": "AUDIT", "аудитом": "AUDIT", "аудите": "AUDIT",
    "audit": "AUDIT",
    "adr": "ADR",
    "бэклог": "BL", "бэклога": "BL", "бэклоге": "BL", "бэклогов": "BL",
    "бэклогом": "BL", "бэклогам": "BL", "backlog": "BL",
    "техдолг": "DEPT", "техдолга": "DEPT", "техдолгом": "DEPT",
    "techdebt": "DEPT",
}
WORD_RE = re.compile(
    r"(?i)(?<![\w-])(" + "|".join(sorted(WORD_PREFIX, key=len,
                                          reverse=True)) +
    r")\s+`?(\d{3,5})(?![0-9])")
# TD-NNN — признанный алиас DEPT-NNNN (записи долга и заголовки);
# массовая замена не требуется. Мигрируют: RSCH/RESEARCH → RS, AUD → AUDIT.
LEGACY = {
    "RSCH": ("RS", 4), "RESEARCH": ("RS", 4), "AUD": ("AUDIT", 4),
}
LEGACY_RE = re.compile(r"\b(RSCH|RESEARCH|AUD)-(\d{1,5})((?:-\d+)?)\b")
STRICT_RE = re.compile(r"\b([A-Z][A-Z0-9]{1,9})-(\d{4,5})\b")
LINK_RE = re.compile(r"\[([^\]]*)\]\(([^)]+)\)")
DOC_PATH_RE = re.compile(
    r"(?:^|/)(?:doc/ai)/([a-z0-9-]+)/(\d{3,5})[.-]")
BARE_RE = re.compile(r"(?<![\w./-])(\d{4,5})(?![\w./-])")
DATE_RE = re.compile(r"\b(?:19|20)\d\d[-./]\d\d(?:[-./]\d\d)?\b")
IGNORE_RE = re.compile(r"doc-ids:ignore")
IGNORE_BEGIN = "<!-- doc-ids:ignore:begin -->"
IGNORE_END = "<!-- doc-ids:ignore:end -->"

CAT_PREFIX = {
    "adr": "ADR", "audit": "AUDIT", "backlog": "BL", "bugs": "BUG",
    "changes": "CHG", "debt": "DEPT", "dept": "DEPT", "plans": "PLAN",
    "qa": "QA", "research": "RS",
}


def parse_registry(path):
    rows = []
    if not os.path.isfile(path):
        return rows
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            if not line.strip() or line.startswith("#"):
                continue
            p = line.rstrip("\n").split("\t")
            if len(p) < 6:
                continue
            rows.append({"prefix": p[0], "cls": p[1], "dir": p[2],
                         "sense": p[3], "fmt": p[4], "status": p[5]})
    return rows


def load_registry(root):
    tpath = os.path.join(root, "templates", "DOC-IDS.tsv")
    lpath = os.path.join(root, "doc", "ai", "DOC-IDS.tsv")
    if not os.path.isfile(tpath):
        tpath = os.path.join(ROOT_DEFAULT, "templates", "DOC-IDS.tsv")
    merged = {}
    order = []
    for row in parse_registry(tpath) + parse_registry(lpath):
        key = (row["prefix"], row["cls"])
        if key not in merged:
            order.append(key)
        merged[key] = row
    return [merged[k] for k in order]


def registry_maps(rows):
    doc_prefix = {}   # prefix -> dir (canon doc rows)
    prefix_dir = {}   # canonical prefix per local dir
    legacy = {}
    reserved = set()
    for r in rows:
        p, cls, d, st = r["prefix"], r["cls"], r["dir"], r["status"]
        if st == "reserved" or cls == "reserved":
            reserved.add(p)
        if cls == "doc" and st in ("canon", "planned", "local"):
            if st == "legacy":
                continue
            doc_prefix[p] = d
            prefix_dir[d.rstrip("/")] = p
        if st == "legacy":
            legacy[p] = d
    return doc_prefix, prefix_dir, legacy, reserved


def validate_registry(rows):
    problems = []
    seen = {}
    for r in rows:
        key = (r["prefix"], r["cls"])
        if key in seen:
            problems.append(("ID-04", f"дубль {r['prefix']}/{r['cls']}"))
        seen[key] = r
    canon = {r["prefix"] for r in rows
             if r["cls"] == "doc" and r["status"] in ("canon", "planned")}
    for r in rows:
        if r["cls"] == "reserved" and r["prefix"] in canon:
            problems.append(("ID-04", f"резерв {r['prefix']} занят"))
    return problems


def load_doc_index(root):
    """Каталог существующих номеров: int -> set(dir), и файлы каталогов."""
    idx = {}
    ai = os.path.join(root, "doc", "ai")
    if not os.path.isdir(ai):
        return idx
    for name in sorted(os.listdir(ai)):
        d = os.path.join(ai, name)
        if not os.path.isdir(d):
            continue
        for fn in os.listdir(d):
            m = re.match(r"^(\d{3,5})[.-]", fn)
            if m:
                idx.setdefault(int(m.group(1)), set()).add(name)
    return idx


def iter_files(root):
    for name in SCAN_FILES:
        p = os.path.join(root, name)
        if os.path.isfile(p):
            yield p
    for top in SCAN_DIRS:
        base = os.path.join(root, top)
        if not os.path.isdir(base):
            continue
        for dirpath, dirnames, filenames in os.walk(base):
            rel = os.path.relpath(dirpath, root).replace(os.sep, "/")
            dirnames[:] = [d for d in dirnames
                           if d not in SKIP_DIRS and
                           not (rel + "/" + d + "/").startswith(
                               SKIP_PREFIXES) and
                           not (rel + "/" + d).startswith(
                               tuple(p.rstrip("/") for p in SKIP_PREFIXES))]
            if rel.startswith(tuple(p.rstrip("/") for p in SKIP_PREFIXES)):
                continue
            for fn in sorted(filenames):
                if not fn.endswith((".md", ".txt")):
                    continue
                yield os.path.join(dirpath, fn)


def strip_code(text):
    """Убирает fenced-блоки (```), сохраняя номера строк."""
    out = []
    fence = False
    for line in text.splitlines():
        if line.lstrip().startswith("```"):
            fence = not fence
            out.append("")
            continue
        out.append("" if fence else line)
    return out


def scan_text(text, rel, doc_index, prefix_dir, reserved):
    findings = []   # (code, rel, line, msg)
    lines = strip_code(text)
    ignore = False
    for no, line in enumerate(lines, 1):
        if IGNORE_BEGIN in line:
            ignore = True
            continue
        if IGNORE_END in line:
            ignore = False
            continue
        if ignore or IGNORE_RE.search(line):
            continue
        work = DATE_RE.sub("DATE", line)
        # ID-02 legacy
        for m in LEGACY_RE.finditer(work):
            canon, width = LEGACY[m.group(1)]
            findings.append(("ID-02", rel, no,
                             f"legacy {m.group(0)} → {canon}-"
                             f"{int(m.group(2)):0{width}d}"))
        # ID-01 word + number
        for m in WORD_RE.finditer(work):
            word, num = m.group(1).lower(), m.group(2)
            pref = WORD_PREFIX.get(word)
            if not pref:
                continue
            findings.append(("ID-01", rel, no,
                             f"«{m.group(0)}» → {pref}-{num}"))
        # ID-01 markdown labels
        for m in LINK_RE.finditer(work):
            label, target = m.group(1), m.group(2)
            dm = DOC_PATH_RE.search(target)
            if not dm:
                continue
            cat, num = dm.group(1), dm.group(2)
            pref = prefix_dir.get(cat) or CAT_PREFIX.get(cat)
            if not pref:
                continue
            if pref + "-" in label.upper():
                continue
            if re.search(r"\b" + re.escape(pref) + r"-\d+", label.upper()):
                continue
            if cat == "plans" and "__" in label:
                continue
            findings.append(("ID-01", rel, no,
                             f"метка [{label}]({target[:40]}) → "
                             f"{pref}-{num}"))
        # ID-03 suspect bare numbers
        for m in BARE_RE.finditer(work):
            num = int(m.group(1))
            dirs = doc_index.get(num, set())
            if len(dirs) != 1:
                continue
            if num in (2026, 2025, 2024, 2027, 9999, 1000):
                continue
            cat = next(iter(dirs))
            pref = prefix_dir.get(cat) or CAT_PREFIX.get(cat)
            if not pref:
                continue
            # если рядом уже есть префикс — не подозрительное
            seg = work[max(0, m.start() - 24):m.end() + 12]
            if re.search(r"\b" + re.escape(pref) + r"-\d*", seg):
                continue
            if re.search(r"\b[A-Z]{2,}-\d*[" + str(num) + "]", seg):
                continue
            findings.append(("ID-03", rel, no,
                             f"голый {num} → {pref}-{num:04d}?"))
    return findings


def check_headers(root, doc_index):
    findings = []
    ai = os.path.join(root, "doc", "ai")
    if not os.path.isdir(ai):
        return findings, 0
    for name in sorted(os.listdir(ai)):
        d = os.path.join(ai, name)
        if not os.path.isdir(d):
            continue
        for fn in sorted(os.listdir(d)):
            m = re.match(r"^(\d{3,5})[.-]", fn)
            if not m or not fn.endswith((".md", ".txt")):
                continue
            num = m.group(1)
            if num == "10000":
                findings.append(("ID-05", f"doc/ai/{name}/{fn}", 1,
                                 "номер 10000 не используется"))
            p = os.path.join(d, fn)
            try:
                with open(p, encoding="utf-8", errors="ignore") as fh:
                    first = next((ln for ln in fh if ln.strip()), "")
            except OSError:
                continue
            # Проверяется собственный ID заголовка: первое слово строки
            # "# <ПРЕФИКС>-<номер>"; ссылки на другие документы в
            # заголовке (например "внедрение RS-0001") — не ошибка.
            mm = re.match(r"#\s+([A-Z]{2,10})-(\d{3,5})\b", first)
            if mm and mm.group(1) in ("ADR", "PLAN", "BUG", "RS", "DEPT",
                                      "QA", "AUDIT", "BL", "CHG"):
                if int(mm.group(2)) != int(num):
                    findings.append(("ID-05", f"doc/ai/{name}/{fn}", 1,
                                     f"заголовок {mm.group(0)} != файл {num}"))
    return findings, 0


def replace_fix(text, rel, doc_index, prefix_dir, fix_suspects=False,
                reserved=None):
    """Безопасные замены по строкам; fenced-блоки не трогаются."""
    out = []
    fence = False
    changes = 0
    ignore = False
    for line in text.splitlines(keepends=True):
        if line.lstrip().startswith("```"):
            fence = not fence
            out.append(line)
            continue
        if fence or IGNORE_RE.search(line):
            out.append(line)
            continue
        if IGNORE_BEGIN in line:
            ignore = True
            out.append(line)
            continue
        if IGNORE_END in line:
            ignore = False
            out.append(line)
            continue
        if ignore:
            out.append(line)
            continue
        orig = line
        # legacy → канон
        def legacy_sub(m):
            nonlocal changes
            canon, width = LEGACY[m.group(1)]
            changes += 1
            return f"{canon}-{int(m.group(2)):0{width}d}{m.group(3)}"
        line = LEGACY_RE.sub(legacy_sub, line)
        # слово + номер → PREFIX-NNNN
        def word_sub(m):
            nonlocal changes
            pref = WORD_PREFIX.get(m.group(1).lower())
            if not pref:
                return m.group(0)
            changes += 1
            return f"{pref}-{m.group(2)}"
        line = WORD_RE.sub(word_sub, line)
        # markdown-метки
        def link_sub(m):
            nonlocal changes
            label, target = m.group(1), m.group(2)
            dm = DOC_PATH_RE.search(target)
            if not dm:
                return m.group(0)
            cat, num = dm.group(1), dm.group(2)
            pref = prefix_dir.get(cat) or CAT_PREFIX.get(cat)
            if not pref:
                return m.group(0)
            if re.search(r"\b" + re.escape(pref) + r"-\d+", label.upper()):
                return m.group(0)
            changes += 1
            return f"[{pref}-{num}]({target})"
        line = LINK_RE.sub(link_sub, line)
        if fix_suspects:
            def bare_sub(m):
                nonlocal changes
                tok = m.group(1)
                if tok in ("2026", "2025", "2024", "2027", "1000"):
                    return tok
                seg = line[max(0, m.start() - 3):m.end() + 3]
                if re.search(r"(?:U\+|[\\xX]0|#|=|\"|')" + re.escape(tok),
                             seg):
                    return tok
                dirs = doc_index.get(int(tok), set())
                if len(dirs) != 1:
                    return tok
                cat = next(iter(dirs))
                pref = prefix_dir.get(cat) or CAT_PREFIX.get(cat)
                if not pref:
                    return tok
                changes += 1
                return f"{pref}-{tok}"
            line = BARE_RE.sub(bare_sub, line)
        out.append(line)
    return "".join(out), changes


def run_check(root, baseline=None, write_baseline=None, fix=False,
              dry_run=False, suggest=False, fix_suspects=False):
    rows = load_registry(root)
    problems = validate_registry(rows)
    doc_prefix, prefix_dir, legacy, reserved = registry_maps(rows)
    doc_index = load_doc_index(root)
    findings = []
    for code, msg in problems:
        findings.append((code, "-", 0, msg))
    files = list(iter_files(root))
    total_changes = 0
    new_baseline = {}
    for path in files:
        rel = os.path.relpath(path, root).replace(os.sep, "/")
        try:
            text = open(path, encoding="utf-8", errors="ignore").read()
        except OSError:
            continue
        if fix:
            new_text, n = replace_fix(text, rel, doc_index, prefix_dir,
                                      fix_suspects=fix_suspects)
            if n and not dry_run:
                with open(path, "w", encoding="utf-8") as fh:
                    fh.write(new_text)
            total_changes += n
            if n:
                print(f"fix: {rel}: {n}")
            text = new_text
        found = scan_text(text, rel, doc_index, prefix_dir, reserved)
        if suggest:
            for item in found:
                if item[0] == "ID-03":
                    print(f"{item[1]}:{item[2]}: {item[3]}")
        findings.extend(found)
    findings.extend(check_headers(root, doc_index)[0])
    if fix:
        print(f"doc-ids-fix: files={len(files)}, changes={total_changes}")
        return 0, findings
    # baseline храповик для ID-03
    base = {}
    if baseline and os.path.isfile(baseline):
        for line in open(baseline, encoding="utf-8"):
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            p = line.split("\t")
            if len(p) >= 2:
                try:
                    base[p[0]] = int(p[1])
                except ValueError:
                    pass
    per_file = {}
    for code, rel, no, msg in findings:
        per_file[rel] = per_file.get(rel, 0) + 1
    if write_baseline:
        with open(write_baseline, "w", encoding="utf-8") as fh:
            fh.write("# file\tcount — храповик ID-01..ID-03 (PLAN-0022)\n")
            for rel in sorted(per_file):
                fh.write(f"{rel}\t{per_file[rel]}\n")
        print(f"doc-ids-baseline: {write_baseline} "
              f"({len(per_file)} файлов)")
    grew = []
    for rel, n in sorted(per_file.items()):
        old = base.get(rel, 0)
        if n > old:
            grew.append(f"{rel}: {n}>{old}")
    for code, rel, no, msg in findings:
        if code == "ID-03":
            continue
        if rel in per_file and per_file.get(rel, 0) <= base.get(rel, 0):
            continue
        print(f"{code} {rel}:{no}: {msg}")
    for g in grew:
        print(f"doc-ids-ratchet {g} (новые находки; --suggest/--fix)")
    n_total = len(findings)
    n_sus = sum(1 for f in findings if f[0] == "ID-03")
    print(f"doc-ids-check: findings={n_total}, suspect={n_sus}, "
          f"files={len(files)}, ratchet_grew={len(grew)}")
    return int(bool(grew)), findings


def self_test():
    import tempfile
    with tempfile.TemporaryDirectory() as tmp:
        os.makedirs(os.path.join(tmp, "templates"), exist_ok=True)
        os.makedirs(os.path.join(tmp, "doc/ai/plans"), exist_ok=True)
        os.makedirs(os.path.join(tmp, "doc/ai/bugs"), exist_ok=True)
        txt = open(os.path.join(ROOT_DEFAULT, "templates/DOC-IDS.tsv"),
                   encoding="utf-8").read()
        open(os.path.join(tmp, "templates/DOC-IDS.tsv"), "w",
             encoding="utf-8").write(txt)
        open(os.path.join(tmp, "doc/ai/plans/0007.plan-x.md"), "w",
             encoding="utf-8").write("# PLAN-0007: x\n")
        open(os.path.join(tmp, "doc/ai/bugs/0003.x.md"), "w",
             encoding="utf-8").write("# BUG-0003: x\n")
        p = os.path.join(tmp, "doc/ai/STATE.md")
        open(p, "w", encoding="utf-8").write(
            "Сделано по плану 0007 и дефект 0003; RSCH-0002; \n"
            "ссылка [план 0007](../plans/0007.plan-x.md).\n")
        old_t = tmp
        # check: есть находки
        rc, found = run_check(old_t, baseline=None)
        codes = {f[0] for f in found}
        assert "ID-01" in codes and "ID-02" in codes, found
        # fix
        rc, found = run_check(old_t, fix=True)
        txt2 = open(p, encoding="utf-8").read()
        assert "PLAN-0007" in txt2 and "BUG-0003" in txt2, txt2
        assert "RS-0002" in txt2, txt2
        rc, found = run_check(old_t, fix=True)
        assert not [f for f in found if f[0] in ("ID-01", "ID-02")], found
        # baseline
        open(p, "w", encoding="utf-8").write("см. 0007 и 0003\n")
        rc, found = run_check(old_t, baseline=None)
        assert rc == 1, found
        bl = os.path.join(tmp, "bl.tsv")
        run_check(old_t, write_baseline=bl)
        rc, found = run_check(old_t, baseline=bl)
        assert rc == 0, found
        # header mismatch
        open(os.path.join(tmp, "doc/ai/bugs/0003.x.md"), "w",
             encoding="utf-8").write("# BUG-0009: x\n")
        rc, found = run_check(old_t, baseline=bl)
        assert rc == 1, found
    print("doc_ids self-test: ok")


def main(argv=None):
    ap = argparse.ArgumentParser(description="Strict doc ID gate")
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--fix", action="store_true")
    ap.add_argument("--fix-suspects", action="store_true")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--suggest", action="store_true")
    ap.add_argument("--baseline", default="")
    ap.add_argument("--write-baseline", default="")
    ap.add_argument("--self-test", action="store_true")
    ap.add_argument("--root", default=".")
    ap.add_argument("root_pos", nargs="?", default="")
    args = ap.parse_args(argv)
    if args.root_pos:
        args.root = args.root_pos
    if args.self_test:
        self_test()
        return 0
    if not os.path.isdir(os.path.join(args.root, "doc", "ai")):
        print("doc-ids-check: SKIP (no doc/ai)")
        return 0
    rc, _found = run_check(args.root, baseline=args.baseline or None,
                           write_baseline=args.write_baseline or None,
                           fix=args.fix, dry_run=args.dry_run,
                           suggest=args.suggest,
                           fix_suspects=args.fix_suspects)
    return rc


if __name__ == "__main__":
    sys.exit(main())
