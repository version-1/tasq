"""Bundle tracked skill resources for clients that cache only the plugin directory."""

import argparse
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "plugins/tasq-tools/skills"
SKILLS = {
    "tasq-cli": "tasq-cli",
    "tasq-permission-check": "tasq-permission-check",
    "tq-issue-planning": "tasq-issue-planning",
}


def resources():
    for source, name in SKILLS.items():
        directory = ROOT / ".agents/skills" / source
        files = subprocess.check_output(["git", "ls-files", "-z", "."], cwd=directory)
        for path in files.decode().split("\0"):
            if not path or path.startswith("evals/"):
                continue
            data = (directory / path).read_bytes()
            if path in ("SKILL.md", "SKILL.ja.md"):
                data = data.replace(f"name: {source}\n".encode(), f"name: {name}\n".encode(), 1)
            yield BUNDLE / name / path, data


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    expected = dict(resources())
    for name in SKILLS.values():
        if BUNDLE / name / "SKILL.md" not in expected:
            raise SystemExit(f"Missing source for {name}")
    stale = {p for p in BUNDLE.rglob("*") if p.is_file()} - expected.keys()
    for path, data in expected.items():
        if path.exists() and path.read_bytes() == data:
            continue
        if args.check:
            stale.add(path)
        else:
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
    if stale:
        for path in sorted(stale):
            print(path.relative_to(ROOT))
        raise SystemExit("Run python3 scripts/sync-tasq-tools.py and review obsolete files.")


if __name__ == "__main__":
    main()
