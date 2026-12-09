#!/usr/bin/env python3
"""Isolated transaction fault injection. No actual systemd, network or root."""
import importlib.util
import hashlib
import pathlib
import tempfile
import time
import unittest

spec = importlib.util.spec_from_file_location("worker",pathlib.Path(__file__).with_name("agent-upgrade-worker.py"))
w = importlib.util.module_from_spec(spec)
spec.loader.exec_module(w)
OLD=b"v0.9.21.1"
NEW=b"v0.9.22"
TARGET=NEW.decode()
HASH=hashlib.sha256(NEW).hexdigest()

class Local:
    def __init__(self, root):
        self.bin=root/"monitor"
        self.state=root/"state"
        self.state.mkdir()
        self.bin.write_bytes(OLD)
        self.active=True
        self.server=False
        self.bad_hash=False
        self.fail_new=False
        self.fail_rollback=False
        self.restarts=0
        self.downloads=0
    def guard(self,require_active=False):
        w.require(not self.server,"server present")
        if require_active:
            w.require(self.healthy(),"unhealthy old Agent")
    def healthy(self):
        return self.active
    def version(self,path):
        return path.read_bytes().decode()
    def download(self,target,expected,dest):
        self.downloads+=1
        dest.write_bytes(b"corrupted" if self.bad_hash else NEW)
        w.require(w.sha(dest)==expected,"bad hash")
    def restart(self):
        self.restarts+=1
        new=self.bin.read_bytes()==NEW
        self.active=not (self.fail_new if new else self.fail_rollback)
    def wait_healthy(self):
        return self.active

class API:
    name="node-A"
    def __init__(self):
        self.id="a"*64
        self.calls=[]
        self.receipt_code=204
        self.verify_code=204
        self.target=TARGET
        self.deadline=int(time.time())+1000
        self.claim=True
    def post(self,path,body):
        self.calls.append((path,dict(body)))
        if path=="poll":
            if not self.claim:
                return 204,None
            self.claim=False
            return 200,{"id":self.id,"node":self.name,"target":self.target,"state":"dispatched","deadline":self.deadline}
        if path=="verify":
            return self.verify_code,None
        return self.receipt_code,None

class TestWorker(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.local=Local(pathlib.Path(self.temp.name))
        self.api=API()
        self.worker=w.Worker(self.local,self.api,{"target":TARGET,"sha256":HASH})
    def outcome(self):
        return [b["outcome"] for path,b in self.api.calls if path=="receipt"][-1]
    def test_success_lost_receipt_no_reinstall(self):
        self.api.receipt_code=0
        self.assertFalse(self.worker.run_once())
        self.assertEqual(self.local.bin.read_bytes(),NEW)
        self.assertEqual(self.local.restarts,1)
        self.assertTrue(self.worker.journal.exists())
        self.assertEqual(w.read_json(self.worker.journal)["outcome"],"succeeded")
        self.api.receipt_code=204
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.local.downloads,1)
        self.assertEqual(self.local.restarts,1)
        self.assertFalse(self.worker.journal.exists())
        self.assertEqual(self.outcome(),"succeeded")
    def test_checksum_refusal(self):
        self.local.bad_hash=True
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.local.bin.read_bytes(),OLD)
        self.assertEqual(self.local.restarts,0)
        self.assertEqual(self.outcome(),"failed")
    def test_failed_start_rolls_back(self):
        self.local.fail_new=True
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.local.bin.read_bytes(),OLD)
        self.assertEqual(self.local.restarts,2)
        self.assertEqual(self.outcome(),"rolled_back")
    def test_telemetry_refusal_rolls_back(self):
        self.api.verify_code=401
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.local.bin.read_bytes(),OLD)
        self.assertEqual(self.outcome(),"rolled_back")
    def test_recovery_prepared(self):
        self.local.bin.write_bytes(NEW)
        self.worker.backup.write_bytes(OLD)
        self.worker.save({"name":self.api.name,"id":self.api.id,"worker":"b"*64,
            "target":TARGET,"target_hash":HASH,"deadline":self.api.deadline,
            "phase":"prepared","previous_hash":hashlib.sha256(OLD).hexdigest()})
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.local.bin.read_bytes(),OLD)
        self.assertEqual(self.local.downloads,0)
        self.assertEqual(self.outcome(),"rolled_back")
    def test_failed_rollback_retains_journal(self):
        self.local.fail_new=True
        self.local.fail_rollback=True
        with self.assertRaises(w.Refused):
            self.worker.run_once()
        self.assertEqual(w.read_json(self.worker.journal)["phase"],"prepared")
        self.assertEqual(self.local.bin.read_bytes(),OLD)
        self.assertFalse(any(p=="receipt" for p,b in self.api.calls))
        self.local.fail_rollback=False
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.outcome(),"rolled_back")
    def test_server_refused_before_poll(self):
        self.local.server=True
        with self.assertRaises(w.Refused):
            self.worker.run_once()
        self.assertEqual(self.api.calls,[])
    def test_wrong_target_refused(self):
        self.api.target="v9.9.9"
        with self.assertRaises(w.Refused):
            self.worker.run_once()
        self.assertEqual(self.local.bin.read_bytes(),OLD)
        self.assertEqual(self.local.downloads,0)
    def test_no_downgrade(self):
        self.local.bin.write_bytes(b"v1.0.0")
        self.assertTrue(self.worker.run_once())
        self.assertEqual(self.api.calls,[])
    def test_external_replacement_not_overwritten(self):
        self.worker.backup.write_bytes(OLD)
        self.local.bin.write_bytes(b"v1.0.0")
        self.worker.save({"name":self.api.name,"id":self.api.id,"worker":"b"*64,
            "target":TARGET,"target_hash":HASH,"deadline":self.api.deadline,
            "phase":"prepared","previous_hash":hashlib.sha256(OLD).hexdigest()})
        with self.assertRaises(w.Refused):
            self.worker.run_once()
        self.assertEqual(self.local.bin.read_bytes(),b"v1.0.0")
        self.assertTrue(self.worker.journal.exists())
    def test_env_not_shell(self):
        p=self.local.state/"env"
        p.write_text("MONITOR_SERVER=https://monitor.test\nMONITOR_NODE_NAME=node-A\nMONITOR_AGENT_TOKEN="+("b"*64)+"\nOTHER=$(touch /tmp/not-executed)\n")
        self.assertEqual(w.parse_agent_env(p),("https://monitor.test","node-A","b"*64))
        p.write_text("MONITOR_SERVER=http://monitor.test\nMONITOR_NODE_NAME=node-A\nMONITOR_AGENT_TOKEN="+("b"*64))
        with self.assertRaises(w.Refused):
            w.parse_agent_env(p)
if __name__=="__main__":
    unittest.main(verbosity=2)
