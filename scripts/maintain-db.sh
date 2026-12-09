#!/usr/bin/env bash
set -euo pipefail
[[ "$EUID" -eq 0 ]] || { echo "root required" >&2;exit 1; }
[[ "${MONITOR_BACKUP_CONFIRMED:-}" == 1 ]] || { echo "Run via sudo monitorctl db-maintain: verified backup required" >&2; exit 1; }
command -v lsof >/dev/null || { echo "lsof required to verify database is offline" >&2;exit 1; }
systemctl is-active --quiet monitor-server.service || { echo "Monitor Server must be running" >&2;exit 1; }
DB=/var/lib/monitor/monitor.db
[[ -f "$DB" ]] || exit 1
systemctl stop monitor-server.service
restart(){ rc=$?;trap - EXIT;if ! systemctl start monitor-server.service;then echo "Server restart failed; database and backup retained" >&2;exit 1;fi;exit "$rc"; }
trap restart EXIT
if lsof "$DB" "$DB-wal" "$DB-shm" 2>/dev/null;then
 echo "Database still open by another process; maintenance refused" >&2;exit 1
fi
runuser -u monitor -- python3 - "$DB" <<'PY'
import sqlite3,sys,os,shutil
path=sys.argv[1]
db=sqlite3.connect(path,timeout=120,isolation_level=None)
try:
    before=os.path.getsize(path)
    result=db.execute("PRAGMA wal_checkpoint(TRUNCATE)").fetchone()
    print("WAL checkpoint (busy,frames,checkpointed):",result)
    if result[0]!=0:raise RuntimeError("WAL checkpoint incomplete")
    if db.execute("PRAGMA quick_check").fetchall()!=[("ok",)]:raise RuntimeError("database quick_check failed")
    pages=db.execute("PRAGMA freelist_count").fetchone()[0]
    size=db.execute("PRAGMA page_size").fetchone()[0]
    mode=db.execute("PRAGMA auto_vacuum").fetchone()[0]
    print("Reusable bytes:",pages*size,"auto_vacuum:",mode)
    if mode!=2 or pages*size>=16*1024*1024:
        required=2*os.path.getsize(path)+64*1024*1024
        if shutil.disk_usage(os.path.dirname(path)).free<required:
            raise RuntimeError("insufficient free space for safe VACUUM; no database rebuild attempted")
        if db.execute("PRAGMA journal_mode=DELETE").fetchone()[0].lower()!="delete":raise RuntimeError("could not switch journal mode safely")
        try:
            db.execute("PRAGMA auto_vacuum=INCREMENTAL")
            db.execute("VACUUM")
        finally:
            if db.execute("PRAGMA journal_mode=WAL").fetchone()[0].lower()!="wal":raise RuntimeError("could not restore WAL mode")
        if db.execute("PRAGMA auto_vacuum").fetchone()[0]!=2:raise RuntimeError("incremental vacuum not enabled")
    if db.execute("PRAGMA quick_check").fetchall()!=[("ok",)]:raise RuntimeError("database quick_check failed after maintenance")
    print("Database quick_check: ok")
    print("Database bytes before:",before,"after:",os.path.getsize(path))
finally:
    db.close()
PY
ls -lh /var/lib/monitor/monitor.db*
df -h /var/lib/monitor
