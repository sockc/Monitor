#!/usr/bin/env python3
# Exercise embedded maintenance code on disposable files only.
from pathlib import Path
import tempfile, sqlite3, subprocess, sys, os, time, json, gzip, shutil
ROOT=Path(__file__).resolve().parent.parent
def embedded(name):
    return (ROOT/"scripts"/name).read_text().split("<<'PY'\n",1)[1].split("\nPY\n",1)[0]
with tempfile.TemporaryDirectory() as tmp:
    root=Path(tmp); db=root/"monitor.db"; backup=root/"backup";backup.mkdir()
    c=sqlite3.connect(db)
    c.execute("CREATE TABLE history(id INTEGER PRIMARY KEY, payload TEXT)")
    c.executemany("INSERT INTO history(payload) VALUES(?)",[("x"*4096,) for _ in range(1500)])
    c.execute("CREATE TABLE account(secret TEXT)");c.execute("INSERT INTO account VALUES('keep')")
    c.commit();c.execute("DELETE FROM history WHERE id>10");c.commit();c.close()
    before=db.stat().st_size
    # Existing auto-vacuum=NONE DB: compact and verify live rows/credentials.
    subprocess.run([sys.executable,"-c",embedded("maintain-db.sh"),str(db)],check=True)
    c=sqlite3.connect(db)
    assert c.execute("PRAGMA quick_check").fetchone()==("ok",)
    assert c.execute("PRAGMA auto_vacuum").fetchone()==(2,)
    assert c.execute("SELECT secret FROM account").fetchone()==("keep",)
    assert c.execute("SELECT COUNT(*) FROM history").fetchone()==(10,)
    c.close();assert db.stat().st_size<before
    for i in range(10):
        f=backup/("monitor-202601%02d-000000.db"%(i+1));f.write_bytes(b"old")
        os.utime(f,(time.time()-40*86400+i,time.time()-40*86400+i))
    foreign=backup/"manual-copy.db";foreign.write_bytes(b"manual")
    symlink=backup/"monitor-20260120-000000.db";symlink.symlink_to(foreign)
    code=embedded("backup.sh").replace('managed=os.path.abspath(dest)=="/var/backups/monitor"','managed=True')
    subprocess.run([sys.executable,"-c",code,str(db),str(backup)],check=True)
    managed=[p for p in backup.glob("monitor-*.db") if not p.is_symlink()]
    assert len(managed)==3 and foreign.exists() and symlink.is_symlink()
    latest=max(managed,key=lambda p:p.stat().st_mtime)
    c=sqlite3.connect(latest);assert c.execute("PRAGMA quick_check").fetchone()==("ok",);assert c.execute("SELECT secret FROM account").fetchone()==("keep",);c.close()
    assert json.loads((root/"backup-status.json").read_text())["count"]==3
    before=set(backup.iterdir())
    broken=root/"broken.db";broken.write_bytes(b"not a database")
    failed=subprocess.run([sys.executable,"-c",code,str(broken),str(backup)])
    assert failed.returncode!=0 and set(backup.iterdir())==before
print("PASS storage compaction, verified backup, rotation and failed-backup preservation")

# Exercise compressed backups and restore bytes from an actual 2+ GiB SQLite
# database, in the AMD64 CI job only. The generated data is disposable.
if "--large" in sys.argv:
    with tempfile.TemporaryDirectory() as tmp:
        root=Path(tmp);db=root/"large.db";dest=root/"backup";dest.mkdir()
        c=sqlite3.connect(db)
        c.execute("CREATE TABLE history(id INTEGER PRIMARY KEY,payload BLOB)")
        c.execute("CREATE TABLE account(secret TEXT)");c.execute("INSERT INTO account VALUES('keep')")
        for i in range(2200):c.execute("INSERT INTO history(payload) VALUES(zeroblob(1048576))")
        c.commit();c.close()
        assert db.stat().st_size>2*1024**3
        started=time.monotonic()
        env=dict(os.environ,MONITOR_BACKUP_COMPRESS="1",MONITOR_BACKUP_TIMEOUT="900",MONITOR_BACKUP_OFFLINE="1")
        subprocess.run([sys.executable,"-c",embedded("backup.sh"),str(db),str(dest)],env=env,check=True,timeout=950)
        files=list(dest.glob("*.db.gz"));assert len(files)==1
        restored=root/"restored.db"
        with gzip.open(files[0],"rb") as f,restored.open("wb") as out:shutil.copyfileobj(f,out,8*1024*1024)
        c=sqlite3.connect(restored);assert c.execute("PRAGMA quick_check").fetchall()==[("ok",)]
        assert c.execute("SELECT COUNT(*) FROM history").fetchone()==(2200,)
        assert c.execute("SELECT secret FROM account").fetchone()==("keep",);c.close()
        print("PASS >2 GiB database backup and gzip restore",db.stat().st_size,files[0].stat().st_size,"seconds",round(time.monotonic()-started,2))

# Budget rotation never removes protected/manual recovery points.
with tempfile.TemporaryDirectory() as tmp:
    root=Path(tmp);db=root/"monitor.db";dest=root/"backup";dest.mkdir()
    c=sqlite3.connect(db);c.execute("CREATE TABLE storage_policy(id INTEGER PRIMARY KEY,backup_limit_mb INTEGER)");c.execute("INSERT INTO storage_policy VALUES(1,32)");c.commit();c.close()
    manual=dest/"monitor-safe-manual.db";manual.write_bytes(b"keep")
    for i in range(5):
        f=dest/("monitor-202612%02d-000000.db"%(i+1))
        with f.open("wb") as out:out.truncate(20*1024*1024)
        os.utime(f,(time.time()-500+i,time.time()-500+i))
    code=embedded("backup.sh").replace('managed=os.path.abspath(dest)=="/var/backups/monitor"','managed=True')
    subprocess.run([sys.executable,"-c",code,str(db),str(dest)],check=True)
    managed=[p for p in dest.glob("monitor-*.db") if p!=manual]
    assert len(managed)==3 and manual.read_bytes()==b"keep"
    status=json.loads((root/"backup-status.json").read_text());assert status["count"]==3 and status["total_bytes"]>status["bytes"]
print("PASS backup budget, manual preservation and protected three recovery points")
