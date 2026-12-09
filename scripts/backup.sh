#!/usr/bin/env bash
set -euo pipefail
[[ "$EUID" -eq 0 ]] || { echo "root required" >&2; exit 1; }
DB=/var/lib/monitor/monitor.db
[[ -f "$DB" ]] || { echo "database not found" >&2; exit 1; }
DEST="${1:-/var/backups/monitor}"
mkdir -p "$DEST"; chmod 700 "$DEST"
umask 077
python3 -u - "$DB" "$DEST" <<'PY'
import os,sqlite3,sys,datetime,fcntl,re,json,tempfile,shutil,time,signal,gzip,hashlib
database,dest=sys.argv[1:]
managed=os.path.abspath(dest)=="/var/backups/monitor"
pattern=re.compile(r"monitor-\d{8}-\d{6}(?:-\d{6})?\.db(?:\.gz)?")
# Only opt-in compressed snapshots; ordinary manual backup remains directly usable.
compress=os.environ.get("MONITOR_BACKUP_COMPRESS")=="1"
offline=os.environ.get("MONITOR_BACKUP_OFFLINE")=="1"
limit=max(10,int(os.environ.get("MONITOR_BACKUP_TIMEOUT","120")))
started=time.monotonic();last=0;previous=0
class BackupTimeout(RuntimeError):pass
def interrupted(*args):raise BackupTimeout("backup interrupted or timed out")
signal.signal(signal.SIGTERM,interrupted)
signal.signal(signal.SIGINT,interrupted)
signal.signal(signal.SIGALRM,interrupted)
def progress(status,remaining,total):
    global last,previous
    now=time.monotonic()
    if now-started>=limit:raise BackupTimeout("backup deadline exceeded")
    if now-last>=2 or remaining==0:
        done=total-remaining
        rate=max(0,(done-previous)/max(0.001,now-last)) if last else 0
        eta=f"{remaining/rate:.0f}s" if rate else "unknown"
        print(f"Backup {done}/{total} pages ({100*done/max(1,total):.1f}%) elapsed {now-started:.0f}s ETA {eta}",flush=True)
        last=now;previous=done
def backups(directory):
    result=[]
    for e in os.scandir(directory):
        if not pattern.fullmatch(e.name) or not e.is_file(follow_symlinks=False):continue
        st=e.stat(follow_symlinks=False)
        result.append((st.st_mtime,e.name,st.st_size))
    return sorted(result,reverse=True)
def total_bytes(directory):
    return sum(e.stat(follow_symlinks=False).st_size for e in os.scandir(directory) if e.is_file(follow_symlinks=False))
def prune(directory,now,budget_mb):
    # Preserve three newest managed recovery points, and all manual files.
    for i,(mtime,name,size) in enumerate(backups(directory)):
        if i>=3 and (i>=7 or now-mtime>30*86400):
            os.unlink(os.path.join(directory,name))
            print("Expired backup removed:",name)
    budget=budget_mb*1024*1024
    for mtime,name,size in reversed(backups(directory)[3:]):
        if total_bytes(directory)<=budget:break
        os.unlink(os.path.join(directory,name));print("Backup budget cleanup:",name)
    if total_bytes(directory)>budget:
        print("Backup soft limit exceeded; protected recovery points or manual files retained",flush=True)
def cleanup_partials(directory):
    # Only known Monitor-generated partial names. Preserve recent files and
    # refuse cleanup if lsof is absent or a file is open.
    import subprocess
    if not shutil.which("lsof"):return
    pat=re.compile(r"monitor-(?:safe-)?\d{8}-\d{6}(?:-\d{6})?\.db(?:\.gz)?\.partial(?:-\d+)?(?:-journal|-wal|-shm)?")
    for e in os.scandir(directory):
        if not pat.fullmatch(e.name) or not e.is_file(follow_symlinks=False):continue
        if time.time()-e.stat(follow_symlinks=False).st_mtime<86400:continue
        try:result=subprocess.run(["lsof","--",e.path],capture_output=True,timeout=10)
        except (OSError,subprocess.TimeoutExpired):continue
        if result.returncode==1 and not result.stdout and not result.stderr:
            os.unlink(e.path);print("Abandoned partial removed:",e.name,flush=True)
def publish_status(directory):
    entries=backups(directory)
    fd,tmp=tempfile.mkstemp(prefix=".backup-status-",dir=os.path.dirname(database))
    try:
        with os.fdopen(fd,"w") as f:
            json.dump({"bytes":sum(x[2] for x in entries),"total_bytes":total_bytes(directory),"count":len(entries),"updated":int(datetime.datetime.now(datetime.timezone.utc).timestamp())},f)
            f.flush();os.fsync(f.fileno());os.fchmod(f.fileno(),0o644)
        os.replace(tmp,os.path.join(os.path.dirname(database),"backup-status.json"))
    finally:
        if os.path.exists(tmp):os.unlink(tmp)
lock=os.open(os.path.join(dest,".backup.lock"),os.O_RDWR|os.O_CREAT|os.O_NOFOLLOW,0o600)
with os.fdopen(lock,"w") as guard:
    try:fcntl.flock(guard,fcntl.LOCK_EX|fcntl.LOCK_NB)
    except BlockingIOError:raise RuntimeError("another backup is running")
    # Older backup scripts did not use the lock. Refuse if an old partial is open.
    if shutil.which("lsof"):
        import subprocess
        for entry in os.scandir(dest):
            if ".db.partial" in entry.name and entry.is_file(follow_symlinks=False):
                r=subprocess.run(["lsof","--",entry.path],capture_output=True,timeout=10)
                if r.returncode==0:raise RuntimeError("older backup still running: "+entry.name)
    signal.alarm(limit)
    print("Backup started; deadline",limit,"seconds",flush=True)
    stamp=datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%d-%H%M%S-%f")
    output=os.path.join(dest,"monitor-"+stamp+".db")
    partial=output+".partial"
    zipped=output+".gz.partial"
    src=dst=None
    try:
        if offline:
            import subprocess
            if not shutil.which("lsof"):raise RuntimeError("offline backup requires lsof")
            if subprocess.run(["lsof","--",database],capture_output=True,timeout=10).returncode==0:raise RuntimeError("offline source is open")
        # Compressed output may temporarily coexist with the verified raw snapshot.
        if shutil.disk_usage(dest).free<(2 if compress else 1)*os.path.getsize(database)+64*1024*1024:
            raise RuntimeError("insufficient space for verified backup; existing backups untouched")
        # After confirmed service stop, copy main file directly only if no
        # WAL frames exist. Otherwise SQLite merges committed WAL.
        if offline and (not os.path.exists(database+"-wal") or os.path.getsize(database+"-wal")==0):
            size=os.path.getsize(database);done=0
            with open(database,"rb") as f,open(partial,"xb") as d:
                while chunk:=f.read(8*1024*1024):
                    d.write(chunk);done+=len(chunk);progress(0,(size-done+4095)//4096,(size+4095)//4096)
                d.flush();os.fsync(d.fileno())
            if done!=size or os.path.getsize(database)!=size:raise RuntimeError("offline source changed")
            dst=sqlite3.connect(partial,timeout=60)
        else:
            src=sqlite3.connect("file:"+database+"?mode=ro",uri=True,timeout=5)
            dst=sqlite3.connect(partial,timeout=60)
            with dst:src.backup(dst,pages=8192,sleep=0.05,progress=progress)
        print("Backup copied; checking SQLite integrity",flush=True)
        dst.set_progress_handler(lambda: int(time.monotonic()-started>=limit),10000)
        if dst.execute("PRAGMA quick_check").fetchall()!=[("ok",)]:raise RuntimeError("backup quick_check failed")
        budget_mb=512
        if dst.execute("SELECT 1 FROM sqlite_master WHERE type='table' AND name='storage_policy'").fetchone():
            row=dst.execute("SELECT backup_limit_mb FROM storage_policy WHERE id=1").fetchone()
            if row and isinstance(row[0],int) and 32<=row[0]<=1048576:budget_mb=row[0]
        dst.close();dst=None
        if src:src.close();src=None
        os.chmod(partial,0o600)
        with open(partial,"rb") as f:os.fsync(f.fileno())
        if compress:
            print("Compressing verified snapshot",flush=True)
            digest=hashlib.sha256()
            with open(partial,"rb") as raw,gzip.open(zipped,"wb",compresslevel=1) as z:
                while chunk:=raw.read(4*1024*1024):
                    digest.update(chunk);z.write(chunk)
            verify=hashlib.sha256()
            with gzip.open(zipped,"rb") as z:
                while chunk:=z.read(4*1024*1024):verify.update(chunk)
            if verify.digest()!=digest.digest():raise RuntimeError("compressed backup verification failed")
            os.chmod(zipped,0o600)
            with open(zipped,"rb") as f:os.fsync(f.fileno())
            output+=".gz"
            os.replace(zipped,output);os.unlink(partial)
        else:os.replace(partial,output)
        signal.alarm(0)
        dfd=os.open(dest,os.O_DIRECTORY)
        try:os.fsync(dfd)
        finally:os.close(dfd)
        print("Backup saved to",output)
        if managed:
            prune(dest,datetime.datetime.now(datetime.timezone.utc).timestamp(),budget_mb)
            cleanup_partials(dest)
            publish_status(dest)
    except Exception:
        if dst:dst.close()
        if src:src.close()
        for f in (partial,partial+"-journal",partial+"-wal",partial+"-shm",zipped):
            if os.path.exists(f):os.unlink(f)
        raise
    finally:signal.alarm(0)
PY
