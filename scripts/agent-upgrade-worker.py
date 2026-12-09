#!/usr/bin/python3
"""Opt-in Linux Agent-only updater. No remote commands, paths or URLs."""
import contextlib
import fcntl
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import secrets
import shutil
import stat
import subprocess
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request

BIN = Path("/usr/local/bin/monitor")
STATE = Path("/var/lib/monitor-agent-upgrade")
CONFIG = Path("/etc/monitor/upgrade.json")
AGENT_ENV = Path("/etc/monitor/agent.env")
LOCK = Path("/run/lock/monitor-maintenance.lock")
SERVICE = "monitor-agent.service"
ENV = {"PATH": "/usr/sbin:/usr/bin:/sbin:/bin", "LANG": "C", "LC_ALL": "C"}
HEX = re.compile(r"[0-9a-f]{64}\Z")
NAME = re.compile(r"[A-Za-z0-9_-]{1,64}\Z")
VERSION = re.compile(r"v(?:0|[1-9][0-9]{0,5})(?:\.(?:0|[1-9][0-9]{0,5})){2,3}\Z")
MAX_BINARY = 64 * 1024 * 1024

class Refused(Exception):
    pass

def require(ok, message):
    if not ok:
        raise Refused(message)

def version_tuple(v):
    require(isinstance(v, str) and VERSION.fullmatch(v), "invalid version")
    parts = tuple(int(x) for x in v[1:].split("."))
    return parts + (0,) * (4-len(parts))

def sha(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024*1024), b""):
            h.update(chunk)
    return h.hexdigest()

def fsync_dir(path):
    fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)

def atomic_write(path, writer, mode=0o600):
    fd, tmp = tempfile.mkstemp(prefix=".monitor-upgrade-", dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as f:
            os.fchmod(f.fileno(), mode)
            writer(f)
            f.flush()
            os.fsync(f.fileno())
        os.replace(tmp, path)
        fsync_dir(path.parent)
    finally:
        if os.path.exists(tmp):
            os.unlink(tmp)

def atomic_copy(src, dest, mode=0o755):
    def write(f):
        with src.open("rb") as inp:
            shutil.copyfileobj(inp, f, 1024*1024)
    atomic_write(dest, write, mode)

def secure_path(path, directory=False, private=False):
    """All existing path components must be root-owned, non-writable by others,
    non-symlink. This deliberately rejects nonstandard installations."""
    for p in [*reversed(path.parents), path]:
        st = p.lstat()
        require(st.st_uid == 0 and not st.st_mode & 0o022, "unsafe local ownership or permissions")
        if p == path and not directory:
            require(stat.S_ISREG(st.st_mode) and st.st_nlink == 1, "unsafe local file")
        else:
            require(stat.S_ISDIR(st.st_mode), "unsafe local directory")
    if private:
        require(not path.lstat().st_mode & 0o077, "local file/directory must be private")

def read_json(path, max_bytes=16384):
    with path.open("rb") as f:
        b = f.read(max_bytes+1)
    require(len(b) <= max_bytes, "local JSON too large")
    result = json.loads(b)
    require(isinstance(result, dict), "invalid local JSON")
    return result

def parse_agent_env(path):
    values = {}
    with path.open("r", encoding="utf-8") as f:
        raw = f.read(8193)
    require(len(raw) <= 8192, "agent config too large")
    for line in raw.splitlines():
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        k, sep, v = line.partition("=")
        if k in ("MONITOR_SERVER", "MONITOR_NODE_NAME", "MONITOR_AGENT_TOKEN"):
            require(sep and k not in values and v and not any(c.isspace() for c in v), "invalid agent env")
            values[k] = v
    server = values.get("MONITOR_SERVER", "")
    u = urllib.parse.urlsplit(server)
    require(u.scheme == "https" and u.hostname and not u.username and not u.password
            and u.path in ("", "/") and not u.query and not u.fragment, "HTTPS origin required")
    name = values.get("MONITOR_NODE_NAME", "")
    token = values.get("MONITOR_AGENT_TOKEN", "")
    require(NAME.fullmatch(name) and HEX.fullmatch(token), "dedicated node token required")
    return server.rstrip("/"), name, token

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None

class API:
    def __init__(self, server, name, token):
        self.server, self.name, self.token = server, name, token
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

    def post(self, path, body):
        req = urllib.request.Request(self.server + "/api/v1/agent-upgrade/" + path,
            data=json.dumps(body).encode(), method="POST",
            headers={"Content-Type": "application/json", "Authorization": "Bearer " + self.token})
        try:
            with self.opener.open(req, timeout=8) as r:
                data = r.read(8193)
                require(len(data) <= 8192, "oversized protocol response")
                return r.status, json.loads(data) if data else None
        except urllib.error.HTTPError as e:
            e.close()
            return e.code, None
        except (OSError, TimeoutError, ValueError):
            return 0, None

class Local:
    def __init__(self):
        self.bin, self.state = BIN, STATE
        arch = {"x86_64":"amd64", "aarch64":"arm64", "arm64":"arm64"}.get(platform.machine())
        require(platform.system() == "Linux" and arch, "unsupported platform")
        self.arch = arch

    def run(self, argv, timeout=20):
        return subprocess.run(argv, env=ENV, stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, timeout=timeout, check=True).stdout.strip()

    def show(self, unit, prop):
        return self.run(["/usr/bin/systemctl", "show", "--property="+prop, "--value", unit])

    def guard(self, require_active=False):
        secure_path(self.bin)
        # Even an inactive Server can share the binary. Fail closed, not just is-active.
        require(self.show("monitor-server.service", "LoadState") == "not-found", "Server unit present")
        require(not os.path.lexists("/etc/monitor/server.env") and not os.path.lexists("/var/lib/monitor/monitor.db"),
                "Server files present")
        require(self.show(SERVICE, "FragmentPath") == "/etc/systemd/system/monitor-agent.service", "unsupported unit")
        secure_path(Path("/etc/systemd/system/monitor-agent.service"))
        require(self.show(SERVICE, "User") == "monitor-agent", "unexpected Agent user")
        command = self.show(SERVICE, "ExecStart")
        require("path=/usr/local/bin/monitor ; argv[]=/usr/local/bin/monitor -mode agent ;" in command
                and command.count("path=") == 1, "unexpected Agent executable")
        if require_active:
            require(self.healthy(), "Agent not running installed binary")

    def healthy(self):
        try:
            if self.show(SERVICE, "ActiveState") != "active":
                return False
            pid = int(self.show(SERVICE, "MainPID"))
            return pid > 1 and os.path.samestat(os.stat("/proc/%d/exe" % pid), self.bin.stat())
        except (OSError, ValueError, subprocess.SubprocessError):
            return False

    def version(self, path):
        # Only invoked on root-owned installed binary or locally pinned verified candidate.
        return self.run([str(path), "-version"], 8)

    def download(self, target, expected, dest):
        asset = "monitor-linux-" + self.arch
        url = "https://github.com/sockc/Monitor/releases/download/" + target + "/" + asset
        self.run(["/usr/bin/curl", "--disable", "--proto", "=https", "--proto-redir", "=https",
                  "--fail", "--location", "--silent", "--show-error", "--connect-timeout", "10",
                  "--max-time", "90", "--max-filesize", str(MAX_BINARY), "--output", str(dest), url], 100)
        require(0 < dest.stat().st_size <= MAX_BINARY and sha(dest) == expected, "pinned SHA256 mismatch")
        dest.chmod(0o700)
        require(self.version(dest) == target, "candidate version mismatch")

    def restart(self):
        self.run(["/usr/bin/systemctl", "restart", SERVICE], 45)

    def wait_healthy(self, seconds=25):
        until = time.monotonic()+seconds
        stable = 0
        while time.monotonic() < until:
            stable = stable+1 if self.healthy() else 0
            if stable >= 3:
                return True
            time.sleep(2)
        return False

class Worker:
    def __init__(self, local, api, config):
        self.local, self.api, self.config = local, api, config
        self.journal = local.state / "job.json"
        self.backup = local.state / "previous"
        self.candidate = local.state / "candidate"

    def save(self, job):
        atomic_write(self.journal, lambda f: f.write(json.dumps(job, sort_keys=True).encode()))

    def finish(self, job, outcome):
        terminal = dict(job, phase="terminal", outcome=outcome)
        self.save(terminal)
        job.update(terminal)

    def validate_journal(self, job):
        require(job.get("name") == self.api.name and HEX.fullmatch(job.get("id", ""))
                and HEX.fullmatch(job.get("worker", "")) and HEX.fullmatch(job.get("target_hash", ""))
                and VERSION.fullmatch(job.get("target", ""))
                and type(job.get("deadline")) is int and job.get("phase") in ("claimed", "prepared", "terminal"),
                "invalid recovery journal")
        if job["phase"] == "prepared":
            require(HEX.fullmatch(job.get("previous_hash", "")), "invalid rollback record")
        if job["phase"] == "terminal":
            require(job.get("outcome") in ("succeeded", "failed", "rolled_back"), "invalid terminal record")

    def body(self, job, outcome):
        return {"name":job["name"], "id":job["id"], "worker":job["worker"], "outcome":outcome}

    def send_terminal(self, job):
        # Terminal states never execute again, even if the receipt is lost.
        if time.time() < job["deadline"]:
            code, _ = self.api.post("receipt", self.body(job,job["outcome"]))
            if code != 204:
                return False
        self.journal.unlink()
        fsync_dir(self.local.state)
        return True

    def rollback(self, job):
        self.local.guard()
        require(self.backup.is_file() and sha(self.backup) == job["previous_hash"], "rollback backup invalid")
        current = sha(self.local.bin)
        require(current in (job["previous_hash"],job["target_hash"]), "binary changed independently; manual recovery required")
        if current != job["previous_hash"]:
            atomic_copy(self.backup,self.local.bin)
        self.local.restart()
        require(self.local.wait_healthy(), "rollback restart not healthy; journal retained")
        self.finish(job,"rolled_back")

    def recover(self):
        job = read_json(self.journal)
        self.validate_journal(job)
        if job["phase"] == "prepared":
            self.rollback(job)
        elif job["phase"] == "claimed":
            # Claimed but not prepared: binary has not been touched.
            self.finish(job,"failed")
        return self.send_terminal(job)

    def verify_telemetry(self, job):
        until = min(time.time()+90,job["deadline"]-15)
        while time.time() < until:
            if not self.local.healthy():
                return False
            code, _ = self.api.post("verify", self.body(job,"succeeded"))
            if code == 204:
                return self.local.healthy()
            if code in (401,403,404):
                return False
            time.sleep(4)
        return False

    def run_once(self):
        if self.journal.exists():
            return self.recover()
        self.local.guard(require_active=True)
        target, expected = self.config["target"], self.config["sha256"]
        if version_tuple(self.local.version(self.local.bin)) >= version_tuple(target):
            return True
        worker = secrets.token_hex(32)
        code, data = self.api.post("poll", {"name":self.api.name,"target":target,"worker":worker})
        if code == 204:
            return True
        if code != 200:
            return False
        require(isinstance(data,dict) and data.get("node")==self.api.name and data.get("target")==target
                and data.get("state")=="dispatched" and HEX.fullmatch(data.get("id",""))
                and type(data.get("deadline")) is int and time.time()<data["deadline"]<=time.time()+1205,
                "invalid dispatched task")
        job = {"name":self.api.name,"id":data["id"],"worker":worker,"target":target,
               "target_hash":expected,"deadline":data["deadline"],"phase":"claimed"}
        self.save(job)
        try:
            require(job["deadline"]-time.time()>200,"insufficient task lifetime")
            self.local.download(target,expected,self.candidate)
            self.local.guard(require_active=True)
            require(version_tuple(self.local.version(self.local.bin))<version_tuple(target),"installed version no longer older")
            require(sha(self.candidate)==expected,"candidate changed")
            job["previous_hash"] = sha(self.local.bin)
            atomic_copy(self.local.bin,self.backup,0o600)
            require(sha(self.backup)==job["previous_hash"],"backup hash mismatch")
            job["phase"]="prepared"
            self.save(job)
            atomic_copy(self.candidate,self.local.bin)
            self.local.restart()
            require(self.local.wait_healthy(),"new Agent failed local health check")
            require(self.verify_telemetry(job),"fresh target telemetry not verified")
        except (Refused,OSError,ValueError,subprocess.SubprocessError):
            # Re-read the durable record after an interrupted write. Never
            # treat an uncertain local commit as permission to reinstall.
            return self.recover()
        # Outside the installation exception handler: if the terminal write
        # fails, leave recovery to the next invocation, not a false receipt.
        self.finish(job,"succeeded")
        return self.send_terminal(job)

@contextlib.contextmanager
def maintenance_lock():
    fd = os.open(LOCK, os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600)
    try:
        st = os.fstat(fd)
        require(st.st_uid==0 and stat.S_ISREG(st.st_mode) and not st.st_mode&0o022 and st.st_nlink==1,"unsafe maintenance lock")
        fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        yield
    finally:
        os.close(fd)

def main():
    require(os.geteuid()==0,"local root authorization required")
    secure_path(AGENT_ENV,private=True)
    secure_path(STATE,directory=True,private=True)
    with maintenance_lock():
        local=Local()
        api=API(*parse_agent_env(AGENT_ENV))
        # Revoking the local upgrade opt-in prevents NEW tasks, but does not
        # strand a previous transaction that still needs recovery.
        journal=STATE/"job.json"
        if journal.exists():
            secure_path(journal,private=True)
            return 0 if Worker(local,api,{}).recover() else 1
        secure_path(CONFIG,private=True)
        config=read_json(CONFIG)
        require(set(config)=={"enabled","target","sha256"} and config["enabled"] is True
                and isinstance(config["target"],str) and VERSION.fullmatch(config["target"])
                and isinstance(config["sha256"],str) and HEX.fullmatch(config["sha256"]),"local exact release authorization required")
        return 0 if Worker(local,api,config).run_once() else 1

if __name__=="__main__":
    try:
        raise SystemExit(main())
    except (Refused,OSError,ValueError,TypeError,subprocess.SubprocessError):
        # Never emit URL, token, API response, or subprocess output.
        print("Monitor Agent updater refused or needs recovery; inspect local journal as root.")
        raise SystemExit(1)
