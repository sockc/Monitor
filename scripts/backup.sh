#!/usr/bin/env bash
set -euo pipefail
[[ "$EUID" -eq 0 ]] || { echo "root required" >&2; exit 1; }
DB=/var/lib/monitor/monitor.db
[[ -f "$DB" ]] || { echo "database not found" >&2; exit 1; }
DEST="${1:-/var/backups/monitor}"
mkdir -p "$DEST"; chmod 700 "$DEST"
python3 - "$DB" "$DEST" <<'PY'
import os,sqlite3,sys,datetime,fcntl,re,json,tempfile,shutil
database,dest=sys.argv[1:]
managed=os.path.abspath(dest)=="/var/backups/monitor"
pattern=re.compile(r"monitor-\d{8}-\d{6}(?:-\d{6})?\.db")
def backups(directory):
    result=[]
    for e in os.scandir(directory):
        if not pattern.fullmatch(e.name) or not e.is_file(follow_symlinks=False):continue
        st=e.stat(follow_symlinks=False)
        result.append((st.st_mtime,e.name,st.st_size))
    return sorted(result,reverse=True)
def prune(directory,now):
    for i,(mtime,name,size) in enumerate(backups(directory)):
        if i>=3 and (i>=7 or now-mtime>30*86400):
            os.unlink(os.path.join(directory,name))
            print("Expired backup removed:",name)
def publish_status(directory):
    entries=backups(directory)
    fd,tmp=tempfile.mkstemp(prefix=".backup-status-",dir=os.path.dirname(database))
    try:
        with os.fdopen(fd,"w") as f:
            json.dump({"bytes":sum(x[2] for x in entries),"count":len(entries),"updated":int(datetime.datetime.now(datetime.timezone.utc).timestamp())},f)
            f.flush();os.fsync(f.fileno());os.fchmod(f.fileno(),0o644)
        os.replace(tmp,os.path.join(os.path.dirname(database),"backup-status.json"))
    finally:
        if os.path.exists(tmp):os.unlink(tmp)
lock=os.open(os.path.join(dest,".backup.lock"),os.O_RDWR|os.O_CREAT|os.O_NOFOLLOW,0o600)
with os.fdopen(lock,"w") as guard:
    fcntl.flock(guard,fcntl.LOCK_EX)
    stamp=datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%d-%H%M%S-%f")
    output=os.path.join(dest,"monitor-"+stamp+".db")
    partial=output+".partial"
    src=dst=None
    try:
        if shutil.disk_usage(dest).free<os.path.getsize(database)+64*1024*1024:
            raise RuntimeError("insufficient space for verified backup; existing backups untouched")
        src=sqlite3.connect("file:"+database+"?mode=ro",uri=True,timeout=60)
        dst=sqlite3.connect(partial,timeout=60)
        with dst:src.backup(dst,pages=256,sleep=0.1)
        if dst.execute("PRAGMA quick_check").fetchall()!=[("ok",)]:raise RuntimeError("backup quick_check failed")
        dst.close();dst=None
        src.close();src=None
        os.chmod(partial,0o600)
        with open(partial,"rb") as f:os.fsync(f.fileno())
        os.replace(partial,output)
        dfd=os.open(dest,os.O_DIRECTORY)
        try:os.fsync(dfd)
        finally:os.close(dfd)
        print("Backup saved to",output)
        if managed:
            prune(dest,datetime.datetime.now(datetime.timezone.utc).timestamp())
            publish_status(dest)
    except Exception:
        if dst:dst.close()
        if src:src.close()
        if os.path.exists(partial):os.unlink(partial)
        raise
PY
