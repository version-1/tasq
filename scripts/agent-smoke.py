"""Smoke-test an installed development bundle with Python 3.10+."""
import errno
import json
import os
from pathlib import Path
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
from urllib.error import HTTPError
from urllib.request import build_opener, ProxyHandler, Request

SERVICES = {"issue-tracker", "web", "agent", "orchestrator"}


def check(condition, detail):
    if not condition:
        raise AssertionError(detail)


def eventually(read, accept):
    deadline = time.monotonic() + 30
    while True:
        value = read()
        if accept(value):
            return value
        if time.monotonic() >= deadline:
            raise TimeoutError(f"Last observation: {value!r}")
        time.sleep(0.2)


def fake_codex():
    """Echo instructions, except for turns held until interrupted."""
    def send(**frame):
        print(json.dumps(frame), flush=True)

    threads = turns = 0
    for line in sys.stdin:
        req = json.loads(line)
        if "id" not in req:
            continue
        method = req["method"]
        if method == "thread/start":
            threads += 1
            send(id=req["id"], result={
                "isolatedDynamicTools": True, "approvalPolicy": "never",
                "sandbox": {"type": "readOnly", "networkAccess": False},
                "thread": {"id": f"thread-{threads}", "ephemeral": True,
                           "cliVersion": "0.179.0", "environments": []},
            })
        elif method == "turn/start":
            turns += 1
            turn = f"turn-{turns}"
            params = req["params"]
            thread = params["threadId"]
            text = params["input"][0]["text"]
            send(id=req["id"], result={"turn": {"id": turn}})
            if text == "hold":
                continue
            send(method="item/completed", params={
                "threadId": thread, "turnId": turn,
                "item": {"type": "agentMessage", "phase": "final_answer", "text": text},
            })
            send(method="turn/completed", params={
                "threadId": thread, "turn": {"id": turn, "status": "completed"},
            })
        elif method in {"initialize", "thread/unsubscribe", "turn/interrupt"}:
            send(id=req["id"], result={})
        else:
            raise ValueError(method)


class Bundle:
    def __init__(self, root):
        self.root = root
        self.env = {"HOME": str(root), "TQ_HOME": str(root / "tasq"),
                    "PATH": f"{root}:{os.environ['PATH']}", "TZ": "UTC"}
        self.http = build_opener(ProxyHandler({}))

    def cli(self, *args, output=False):
        command = ["tqdev"]
        if output:
            command.extend(["--output", "json"])
        result = subprocess.run([*command, *map(str, args)], cwd=self.root,
                                env=self.env, text=True, stdout=subprocess.PIPE,
                                check=True, timeout=120)
        return json.loads(result.stdout) if output else result.stdout

    def install_services(self, source):
        dest = self.root / "tasq/system/bin"
        dest.mkdir(parents=True, exist_ok=True)
        for name in SERVICES:
            shutil.copy2(source / name, dest / name)

    def install(self, source):
        try:
            self.cli("agent", "task", "--help")
        except subprocess.CalledProcessError as error:
            raise SystemExit("Install a matching tqdev with Agent task support.") from error
        check("agent" in self.cli("service", "--help"), "Need four-service tqdev")
        self.install_services(source)
        upstream = self.root / "upstream"
        subprocess.run(["git", "init", "-q", "-b", "main", upstream],
                       env=self.env, check=True)
        subprocess.run(["git", "-C", upstream, "-c", "user.name=Smoke",
                        "-c", "user.email=smoke@example.test", "commit",
                        "-q", "--allow-empty", "-m", "Initial commit"],
                       env=self.env, check=True)
        ssh = self.root / "ssh"
        ssh.write_text('#!/bin/sh\nexec git upload-pack "$HOME/upstream"\n')
        ssh.chmod(0o700)
        stub = self.root / "codex"
        stub.write_text(f"#!{sys.executable}\n" + Path(__file__).read_text())
        stub.chmod(0o700)
        for target in [(), ("orchestrator",), ("agent",)]:
            self.cli("migrate", *target)

    def status(self):
        return {s["name"]: s for s in self.cli("service", "status", output=True)}

    def start(self, legacy=False):
        for key in ("TQ_API_URL", "TQ_AGENT_URL"):
            self.env.pop(key, None)
        # Force the launcher to resolve alternate origins, even on an idle host.
        with socket.socket() as guard:
            try:
                guard.bind(("127.0.0.1", 37654))
            except OSError as error:
                if error.errno != errno.EADDRINUSE:
                    raise
            self.cli("service", "start", "-y")
        states = eventually(self.status, lambda rows: rows.keys() == SERVICES and
                            all(s["state"] == "running" for s in rows.values()))

        def origin(name):
            check(0 < states[name]["port"] <= 65535, states[name])
            return f"http://127.0.0.1:{states[name]['port']}"

        self.env.update(TQ_AGENT_URL=origin("agent"), TQ_API_URL=origin("issue-tracker"))
        self.web = origin("web")
        self.agent = origin("agent")
        check(states["agent"]["port"] != 37654, states)
        if legacy:
            return
        for app, peer, name in [(self.web, self.agent, "agent"),
                                (self.agent, self.web, "issue-tracker")]:
            with self.http.open(app + "/ui/peer", timeout=5) as response:
                actual = response.read().decode()
                check(actual == peer, (app, actual, peer))
            req = Request(peer + "/ui/health", headers={"Origin": app})
            with self.http.open(req, timeout=5) as response:
                check(response.headers.get("Access-Control-Allow-Origin") == app, app)
                check(response.read().decode() == name, name)
        with self.http.open(self.web + "/", timeout=5) as response:
            check(b"<html" in response.read().lower(), "Missing Web application")
        for name in SERVICES:
            self.cli("logs", name, "-n", 1)

    def stop(self):
        self.cli("service", "stop")
        states = self.status()
        check(states.keys() == SERVICES and
              all(s["state"] == "stopped" for s in states.values()), states)

    def task(self, project, action, *args):
        return self.cli("agent", "task", action, *args, "--project", project, output=True)

    def create(self, name, instruction, project="alpha"):
        return self.task(project, "create", "--name", name, "--instruction",
                         instruction, "--started-at", "2099-01-01T00:00:00Z")

    def agent_task(self, task, suffix="", method="GET", fields=None, status=200):
        path = f"/api/v1/projects/{task['project_id']}/tasks/{task['id']}"
        body = json.dumps(fields).encode() if fields is not None else None
        req = Request(self.agent + path + suffix, data=body, method=method,
                      headers={"Content-Type": "application/json"})
        try:
            response = self.http.open(req, timeout=10)
        except HTTPError as error:
            if error.code != status:
                raise
            response = error
        with response:
            check(response.status == status, (path, response.status))
            if status not in (204, 404):
                return json.load(response)

    def history(self, task, state):
        return eventually(lambda: self.task("alpha", "runs", task["id"]),
                          lambda runs: runs and runs[0]["status"] == state)


def migration(b, source):
    task = b.create("existing", "saved")
    run = b.task("alpha", "run", task["id"])
    history = b.history(task, "succeeded")
    check(history[0]["id"] == run["id"], history)

    b.stop()
    b.install_services(source)
    b.start()
    path = f"/projects/{task['project_id']}/tasks/{task['id']}"
    with b.http.open(b.agent + path, timeout=5) as response:
        check(b"<html" in response.read().lower(), path)
    check(b.agent_task(task)["id"] == task["id"], task)
    check(b.agent_task(task, "/runs") == history, history)
    b.task("alpha", "update", task["id"], "--instruction", "updated")
    check(b.agent_task(task)["instruction"] == "updated", task)
    check_ui(b, task, run)
    check_agent_outage(b)


def check_ui(b, task, run):
    frontend = Path(__file__).resolve().parents[1] / "cmd/web/frontend"
    subprocess.run(["npm", "test", "-w", "@tasq/agent", "--", "smoke/migration.test.tsx"],
                   cwd=frontend, check=True, timeout=60,
                   env={**os.environ, "TASQ_SMOKE_AGENT": b.agent, "TASQ_SMOKE_TASK": str(task["id"]),
                        "TASQ_SMOKE_RUN": str(run["id"])})
    saved = b.task("alpha", "get", task["id"])
    check(saved["instruction"] == "updated from UI", saved)
    for key in ("alpha", "beta"):
        created = [row for row in b.task(key, "list") if row["id"] != task["id"]]
        check(sorted(row["name"] for row in created) == ["Multiple", "existing"], created)
        for row in created:
            check(not row["enabled"] and not b.task(key, "runs", row["id"]), row)
            b.agent_task(row, method="DELETE", status=204)
    b.agent_task(task, method="DELETE", status=204)


def check_agent_outage(b):
    os.kill(b.status()["agent"]["pid"], signal.SIGTERM)
    eventually(b.status, lambda rows: rows["agent"]["state"] == "stopped")
    issue = b.cli("issue", "create", "--project", "alpha", "--title", "Offline", output=True)
    b.cli("issue", "rename", issue["id"], "Updated")
    check(b.cli("issue", "get", issue["id"], output=True)["title"] == "Updated", issue)
    with b.http.open(b.web + "/dashboard", timeout=5) as response:
        check(b"<html" in response.read().lower(), "Missing Issue Tracker")

    b.stop()
    b.start()


def lifecycle(b):
    a = b.create("report", "before")
    other = b.create("report", "independent", "beta")
    check(a["project_id"] != other["project_id"], other)
    foreign = dict(a, project_id=other["project_id"])
    b.agent_task(foreign, status=404)
    fields = {k: a[k] for k in ("name", "enabled", "started_at", "repeat")}
    fields["instruction"] = "after"
    b.agent_task(foreign, method="PUT", fields=fields, status=404)
    check(b.task("alpha", "get", a["id"])["instruction"] == "before", a)
    b.agent_task(a, method="PUT", fields=fields)
    check(b.task("alpha", "get", a["id"])["instruction"] == "after", a)
    run = b.agent_task(a, "/runs", "POST", status=202)
    history = b.history(a, "succeeded")
    check(len(history) == 1 and history[0]["id"] == run["id"], history)
    saved = b.task("alpha", "get-run", a["id"], run["id"])
    check(saved["instruction"] == saved["final_answer"] == "after", saved)
    agent_history = b.agent_task(a, "/runs")
    check([row["id"] for row in agent_history] == [saved["id"]], agent_history)
    b.agent_task(foreign, "/runs", status=404)
    check(b.agent_task(a)["session"]["thread_id"], a)
    b.agent_task(a, "/session/reset", "POST")
    check(b.task("alpha", "get", a["id"])["session"]["thread_id"] is None, a)
    check(b.task("alpha", "runs", a["id"]) == history, history)
    check(b.agent_task(a, "/runs") == agent_history, agent_history)
    b.task("alpha", "update", a["id"], "--instruction", "hold")
    active = b.task("alpha", "run", a["id"])
    b.history(a, "running")
    b.agent_task(a, f"/runs/{active['id']}/cancel", "POST")
    check(b.history(a, "cancelled")[1:] == history, history)
    b.agent_task(a, method="DELETE", status=204)
    b.agent_task(a, "/runs", status=404)
    check(not b.task("alpha", "list"), a)
    check(b.task("beta", "list") == [other], other)
    return other


def recovery(b, other):
    once = b.task("alpha", "create", "--name", "once", "--instruction", "once")
    original = b.history(once, "succeeded")
    check(len(original) == 1 and original[0]["trigger"] == "scheduled", original)

    # Fill all ten default slots before admitting one more manual run.
    running = []
    for i in range(10):
        task = b.create(f"busy-{i}", "hold")
        run = b.task("alpha", "run", task["id"])
        b.history(task, "running")
        running.append((task, run["id"]))
    waiting = b.create("waiting", "resume")
    queued = b.task("alpha", "run", waiting["id"])
    b.history(waiting, "queued")
    b.stop()
    b.start()
    resumed = b.history(waiting, "succeeded")
    check(len(resumed) == 1 and resumed[0]["id"] == queued["id"], resumed)
    for task, run_id in running:
        rows = b.history(task, "interrupted")
        check(len(rows) == 1 and rows[0]["id"] == run_id, rows)
    check(b.task("alpha", "runs", once["id"]) == original, original)
    check(b.agent_task(other)["instruction"] == "independent", other)


def main():
    base = Path(__file__).resolve().parents[1] / ".tmp"
    base.mkdir(exist_ok=True)
    tmp = Path(tempfile.mkdtemp(dir=base))
    bundle = Bundle(tmp)
    stopped = True
    try:
        source = Path(sys.argv[1]).resolve()
        bundle.install(Path(sys.argv[-1]).resolve())
        stopped = False
        try:
            bundle.start(legacy=True)
            for key in ("alpha", "beta"):
                bundle.cli("project", "add", f"git@example.test:team/{key}.git", "--slug", key)
            migration(bundle, source)
            recovery(bundle, lifecycle(bundle))
        finally:
            bundle.stop()
            stopped = True
    finally:
        if stopped:
            shutil.rmtree(tmp)
        else:
            print(f"Stop failed. Preserving isolated home: {tmp}", file=sys.stderr)
    print("Agent smoke test passed")


if __name__ == "__main__":
    if Path(sys.argv[0]).name == "codex":
        fake_codex()
    elif len(sys.argv) in (2, 3):
        main()
    else:
        sys.exit("Usage: python3 scripts/agent-smoke.py NEW_BIN [OLD_BIN]")
