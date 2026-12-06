"""Build a ZIP of the reviewed coursework using the public SHA-256 manifest."""
import hashlib
from io import BytesIO
from pathlib import Path, PurePosixPath
import re
import sys
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo


ROOT = Path(__file__).resolve().parents[1]
MANIFEST = "public-files.sha256"


def reviewed_bytes(name):
    rel = PurePosixPath(name)
    if rel.is_absolute() or str(rel) != name or ".." in rel.parts or "\\" in name:
        raise ValueError(f"Недопустимый путь в списке: {name!r}")
    path = ROOT / rel
    if path.resolve() != path or not path.is_file():
        raise ValueError(f"Нужен обычный файл без символьных ссылок: {name}")
    return path.read_bytes()


def build():
    manifest = reviewed_bytes(MANIFEST)
    files = {MANIFEST: manifest}
    for line in manifest.decode("utf-8").splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  (.+)", line)
        if not match:
            raise ValueError("Неверная запись в списке файлов")
        expected, name = match.groups()
        if name in files:
            raise ValueError(f"Повтор файла: {name}")
        content = reviewed_bytes(name)
        if hashlib.sha256(content).hexdigest() != expected:
            raise ValueError(f"Файл изменился после проверки: {name}")
        files[name] = content

    buffer = BytesIO()
    with ZipFile(buffer, "w") as archive:
        for name, content in sorted(files.items()):
            info = ZipInfo(name)  # Fixed ZIP timestamp, no host paths or extra fields.
            info.create_system = 3
            mode = 0o755 if name.endswith("/smoke.sh") else 0o644
            info.external_attr = (0o100000 | mode) << 16
            archive.writestr(info, content, compress_type=ZIP_DEFLATED)
    return buffer.getvalue()


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("Запуск: python3 scripts/make_submission.py ПУТЬ_К_НОВОМУ_ZIP")
    try:
        payload = build()
        with Path(sys.argv[1]).open("xb") as output:
            output.write(payload)
        print(f"ZIP готов. SHA-256 {hashlib.sha256(payload).hexdigest()}")
    except (OSError, ValueError) as error:
        sys.exit(str(error))
