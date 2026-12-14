"""Generate and validate the local demo without contacting Telegram or a shared database."""
import csv
import io
import os
from datetime import datetime, timedelta
from pathlib import Path
import shutil
import subprocess
import tempfile
from zoneinfo import ZoneInfo

root = Path(__file__).resolve().parents[1]
days = int(os.getenv("DAYS") or 7)
if not 1 <= days <= 60:
    raise SystemExit("DAYS должен быть от 1 до 60")
end = datetime.now(ZoneInfo("Europe/Moscow")).date()
start = end - timedelta(days=days - 1)
for tool in ("initdb", "pg_ctl", "go"):
    if not shutil.which(tool):
        raise SystemExit(f"Для проверки нужен {tool} в PATH")

with tempfile.TemporaryDirectory(prefix="itam-", dir="/tmp") as tmp:
    db = Path(tmp) / "db"
    env = {k: v for k, v in os.environ.items() if not k.startswith(("PG", "TELEGRAM_", "DEV_AUTH_", "DIRECTORATE_"))}
    env.update(DATABASE_URL=f"postgres://itam@localhost/postgres?host={tmp}&sslmode=disable",
               ITAM_LOCAL_POSTGRES="1", APP_ENV="development", NOTIFICATIONS="off")
    subprocess.run(["initdb", "-D", db, "-U", "itam", "--auth-local=trust", "--auth-host=reject",
                    "--locale=C", "-E", "UTF8"], check=True, stdout=subprocess.DEVNULL, env=env)
    ctl = ["pg_ctl", "-D", db, "-s", "-w"]
    subprocess.run(ctl + ["-l", tmp + "/log", "-o", f"-k {tmp} -h ''", "start"], check=True, env=env)
    try:
        # Empty database, no migrations or seeds. The demo supplies all relations in one query.
        report = subprocess.check_output(["go", "run", ".", "analytics-export", str(start), str(end), "--demo"],
                                         cwd=root / "backend", env=env)
    finally:
        subprocess.run(ctl + ["stop", "-m", "fast"], check=True, env=env)

rows = list(csv.DictReader(io.StringIO(report.decode("utf-8-sig")), delimiter=";"))
total = rows[0]
if total["Срез"] != "Всего" or len(rows) != 24 or not all(r["Источник данных"].startswith("ДЕМО") for r in rows):
    raise SystemExit("Неверная структура демоотчёта")
if not 0 < int(total["DAU"]) <= int(total["WAU"]) <= int(total["MAU"]) <= 600:
    raise SystemExit("Неверное соотношение DAU, WAU, MAU")
if int(total["Новые профили"]) != 10 * days:
    raise SystemExit("Ожидалось 10 новых профилей на каждый день")
rate = 100 * int(total["Активированные новички"]) / int(total["Новые профили"])
if abs(rate - float(total["Активация новичков (%)"])) > 0.051:
    raise SystemExit("Не совпала активация")
for row in rows:
    for key, value in row.items():
        if key.endswith("(%)") and value and not 0 <= float(value) <= 100:
            raise SystemExit(f"Ошибка расчёта {key}")
for key in ("Посещения", "Отмены"):
    if sum(int(r[key]) for r in rows if r["Срез"] == "Карточка") != int(total[key]):
        raise SystemExit(f"Не совпала сумма по карточкам для {key}")

output = root / "tmp" / "analytics" / f"itam-demo-{start}-{end}.csv"
output.parent.mkdir(parents=True, exist_ok=True)
if output.exists() and output.read_bytes() != report:
    output = output.with_name(f"{output.stem}-{datetime.now():%H%M%S}.csv")
output.write_bytes(report)
print(f"ДЕМО · {start} — {end} · проверки пройдены")
for key, value in total.items():
    if value and key not in ("С", "По", "Срез", "Источник данных"):
        print(f"{key}  {value}")
print(output)
image = output.with_suffix(".png")
image.write_bytes(subprocess.check_output(["go","run","./cmd/dashboard"], input=report, cwd=root/"backend", env=env))
print(image)
courses = output.with_name(output.stem + "-courses.csv")
courses.write_bytes(subprocess.check_output(["go", "run", "./cmd/dashboard", "--courses"], input=report, cwd=root/"backend", env=env))
print(courses)
course = os.getenv("COURSE", "backend-golang")
if course not in {row["Код карточки"] for row in rows if row["Тип"] == "course" and row["Срез"] == "Карточка"}:
    raise SystemExit("Неизвестный курс. Коды указаны в CSV курсов.")
card = output.with_name(output.stem + "-" + course + ".png")
card.write_bytes(subprocess.check_output(["go", "run", "./cmd/dashboard", course], input=report, cwd=root/"backend", env=env))
print(card)
