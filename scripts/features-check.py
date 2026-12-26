#!/usr/bin/env python3
# File: "features-check.py"
# Гейт артефакта FEATURES (REQ-DOC-003): производный FEATURES.pdf должен
# соответствовать текущему состоянию проекта, а не устареть.
#
# Проверяет:
#   * FEATURES.md существует (иначе SKIP — артефакт не заведён);
#   * FEATURES.pdf существует и непустой;
#   * FEATURES.pdf несёт отпечаток FEATURES-SHA256:<sha256(FEATURES.md)> —
#     если Markdown изменился, а PDF не пересобран, отпечаток не сходится;
#   * FEATURES.pdf несёт текущую версию из VERSION.txt — если версия
#     поднята, а PDF не пересобран, в PDF остаётся старый номер.
#
# Сборка PDF: `make features-pdf` (build_features.py, профиль features).
# Сообщения — английские, комментарии — русский (кодинг-стандарт).
#
# Usage: python3 scripts/features-check.py [--root DIR]
# Код возврата: 0 — ок/SKIP, 1 — находка, 2 — ошибка использования.
#
# EOF: "features-check.py"
import argparse
import hashlib
import os
import shutil
import subprocess
import sys


def read(path):
    with open(path, encoding="utf-8") as fh:
        return fh.read()


def main():
    ap = argparse.ArgumentParser(description="FEATURES artifact freshness gate")
    ap.add_argument("--root", default=os.path.dirname(
        os.path.dirname(os.path.abspath(__file__))))
    args = ap.parse_args()
    root = args.root

    md_path = os.path.join(root, "FEATURES.md")
    pdf_path = os.path.join(root, "FEATURES.pdf")
    ver_path = os.path.join(root, "VERSION.txt")

    if not os.path.isfile(md_path):
        print("features-check: SKIP (no FEATURES.md)")
        return 0

    errors = []

    md_text = read(md_path)
    digest = hashlib.sha256(md_text.encode("utf-8")).hexdigest()
    marker = f"FEATURES-SHA256:{digest}"

    if not os.path.isfile(pdf_path) or os.path.getsize(pdf_path) == 0:
        errors.append("FEATURES.pdf is missing or empty (run `make features-pdf`)")
    else:
        extractor = shutil.which("pdftotext")
        if not extractor:
            print("features-check: SKIP pdf checks (pdftotext not found)")
            return 0 if not errors else 1
        proc = subprocess.run([extractor, pdf_path, "-"],
                              capture_output=True, text=True)
        if proc.returncode != 0:
            errors.append("FEATURES.pdf: pdftotext failed")
        else:
            text = proc.stdout
            if marker not in text:
                errors.append("FEATURES.pdf is stale: fingerprint does not "
                              "match FEATURES.md (run `make features-pdf`)")
            # Версия в PDF берётся из VERSION.txt при сборке; расхождение
            # означает, что VERSION.txt подняли, а PDF не пересобран.
            if os.path.isfile(ver_path):
                version = read(ver_path).strip()
                if version and version not in text:
                    errors.append(f"FEATURES.pdf is stale: version {version} "
                                  f"(VERSION.txt) not found in PDF "
                                  f"(run `make features-pdf`)")

    for e in errors:
        print(f"features-check: FAIL {e}")
    if errors:
        return 1
    print("features-check: PASS")
    return 0


if __name__ == "__main__":
    sys.exit(main())
