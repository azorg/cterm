#!/usr/bin/env python3
"""Гейт процесса внешнего аудита и дефектов (ai-rnd REGULATION §5.16).

Проверяет шаблоны (дефект, внешний аудит, итоговый отчёт) и, если в
проекте ведётся внешний аудит, его артефакты: документ сессий, находки
с первопричиной и явным upstream-ответом, итоговый отчёт MD+PDF с
отпечатком AUDIT-REPORT-SHA256. Без внешнего аудита — PASS после
проверки шаблонов.
"""
import glob
import hashlib
import os
import re
import shutil
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

BUG_TEMPLATES = ("templates/bug.md", "doc/ai/quality/BUG-TEMPLATE.md",
                 "doc/ai/bugs/BUG-TEMPLATE.md", "doc/ai/bugs/README.md")
BUG_TOKENS = ("UPSTREAM", "CORE", "MIXED", "Классификация",
              "Исходный заимствованный код", "Затронут ли исходный",
              "Уместно ли", "Вывод:", "ПРИМЕНИМО")
AUDIT_TEMPLATES = ("templates/external-audit.md",
                   "doc/ai/quality/EXTERNAL-AUDIT-TEMPLATE.md")
REPORT_TEMPLATES = ("templates/external-audit-report.md",
                    "doc/ai/quality/EXTERNAL-AUDIT-REPORT-TEMPLATE.md")
AUDIT_TOKENS = ("Учёт сессий", "План мероприятий", "Находки",
                "первопричина", "upstream")
REPORT_TOKENS = ("AUDIT-REPORT-SHA256", "4.1", "Заимствованный код",
                 "upstream", "Перечень")


def read(path):
    with open(path, encoding="utf-8") as fh:
        return fh.read()


def first_existing(paths):
    for rel in paths:
        p = os.path.join(ROOT, rel)
        if os.path.isfile(p):
            return rel, p
    return None, None


def main():
    bad = []

    bug_rel, bug = first_existing(BUG_TEMPLATES)
    if not bug:
        bad.append("нет шаблона/правил баг-отчёта")
    else:
        text = read(bug)
        for tok in BUG_TOKENS:
            if tok not in text:
                bad.append(f"{bug_rel}: нет '{tok}'")

    aud_rel, aud = first_existing(AUDIT_TEMPLATES)
    if not aud:
        bad.append("нет шаблона внешнего аудита")
    else:
        text = read(aud)
        for tok in AUDIT_TOKENS:
            if tok not in text:
                bad.append(f"{aud_rel}: нет '{tok}'")

    rep_rel, rep = first_existing(REPORT_TEMPLATES)
    if not rep:
        bad.append("нет шаблона итогового отчёта аудита")
    else:
        text = read(rep)
        for tok in REPORT_TOKENS:
            if tok not in text:
                bad.append(f"{rep_rel}: нет '{tok}'")

    docs = []
    for p in sorted(glob.glob(os.path.join(ROOT, "doc/ai/audit/*external-audit*.md"))):
        if "report" in os.path.basename(p):
            continue
        docs.append(p)
    for p in docs:
        rel = os.path.relpath(p, ROOT)
        text = read(p)
        for tok in ("Учёт сессий", "Находки", "первопричина"):
            if tok not in text:
                bad.append(f"{rel}: нет '{tok}'")
        if "План" not in text:
            bad.append(f"{rel}: нет плана мероприятий")
        if "upstream" not in text:
            bad.append(f"{rel}: нет явного upstream-ответа")
        for m in sorted(set(re.findall(r"doc/ai/bugs/(\d{4})", text))):
            hits = glob.glob(os.path.join(ROOT, f"doc/ai/bugs/{m}.*.md"))
            if not hits:
                bad.append(f"{rel}: упомянут отсутствующий bugs/{m}")
                continue
            bt = read(hits[0])
            for tok in ("Классификация", "Исходный заимствованный код",
                        "Затронут ли исходный", "Уместно ли", "Вывод:"):
                if tok not in bt:
                    bad.append(f"bugs/{m}: нет '{tok}'")

    if docs:
        reps = sorted(glob.glob(os.path.join(
            ROOT, "doc/ai/audit/*external-audit-report*.md")))
        if not reps:
            bad.append("есть внешний аудит, но нет итогового отчёта MD")
        for rp in reps:
            rel = os.path.relpath(rp, ROOT)
            text = read(rp)
            for tok in REPORT_TOKENS:
                if tok not in text:
                    bad.append(f"{rel}: нет '{tok}'")
            pdf = rp[:-3] + ".pdf"
            if not os.path.isfile(pdf) or os.path.getsize(pdf) == 0:
                bad.append(f"{rel}: нет PDF")
            elif shutil.which("pdftotext"):
                sha = hashlib.sha256(text.encode("utf-8")).hexdigest()
                out = subprocess.run(["pdftotext", pdf, "-"],
                                     capture_output=True, text=True).stdout
                if "AUDIT-REPORT-SHA256" not in out or \
                        sha not in out.replace("\n", "").replace(" ", ""):
                    bad.append(f"{rel}: отпечаток PDF не совпадает")

    forked = os.path.isdir(os.path.join(ROOT, "forked"))
    fork_reg = os.path.join(ROOT, "doc/FORK-BUGS.md")
    if forked and not os.path.isfile(fork_reg):
        bad.append("есть forked/, но нет реестра doc/FORK-BUGS.md")
    if os.path.isfile(fork_reg):
        text = read(fork_reg)
        for tok in ("UPSTREAM", "CORE", "MIXED", "Происхождение"):
            if tok not in text:
                bad.append(f"doc/FORK-BUGS.md: нет '{tok}'")

    if bad:
        print("audit-check: FAIL")
        for b in bad:
            print("  -", b)
        return 1
    state = "внешний аудит ведётся" if docs else "внешний аудит не ведётся"
    print(f"audit-check: PASS ({state}; шаблоны проверены)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
