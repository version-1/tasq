"""Run with uv run --with PyYAML --with jsonschema python docs/openapi/check_agent.py."""
from datetime import datetime
from pathlib import Path
import re

import yaml
from jsonschema import Draft202012Validator, FormatChecker

spec = yaml.safe_load(Path(__file__).with_name("agent.yml").read_text())
schemas = spec["components"]["schemas"]
formats = FormatChecker()


@formats.checks("date-time", raises=ValueError)
def timestamp(value):
    if not isinstance(value, str):
        return True
    return bool(re.fullmatch(r"\d{4}-\d\d-\d\d[Tt]\d\d:\d\d:\d\d(?:\.\d+)?(?:[Zz]|[+-]\d\d:\d\d)", value)
                and datetime.fromisoformat(value.upper().replace("Z", "+00:00")).tzinfo)


def validator(schema):
    return Draft202012Validator({"components": spec["components"], "allOf": [schema]},
                                format_checker=formats)


def check(node):
    if isinstance(node, list):
        return sum(map(check, node))
    if not isinstance(node, dict):
        return 0
    if "$ref" in node:
        target = spec
        assert node["$ref"].startswith("#/")
        for key in node["$ref"][2:].split("/"):
            target = target[key]
    examples = node.get("examples", [])
    for example in examples:
        validator(node).validate(example)
    return len(examples) + sum(map(check, node.values()))


def reject(name, value):
    if validator(schemas[name]).is_valid(value):
        raise AssertionError(f"{name} accepted {value}")


operations = set()
for path, item in spec["paths"].items():
    params = [spec["components"]["parameters"][p["$ref"].split("/")[-1]]
              for p in item["parameters"]]
    assert {p["name"] for p in params} == set(re.findall(r"{(\w+)}", path))
    assert all(p["required"] and p["in"] == "path" for p in params)
    for method, operation in item.items():
        if method == "parameters":
            continue
        assert operation["operationId"] not in operations
        operations.add(operation["operationId"])
        assert any(code.startswith("2") for code in operation["responses"])
assert len(operations) == 10

for schema in schemas.values():
    Draft202012Validator.check_schema(schema)
print(f"Resolved local references and validated {check(spec)} examples")

once, daily = schemas["CreateTask"]["examples"]
idle, completed, queued, running = schemas["Task"]["examples"]
runs = schemas["Run"]["examples"]
for change in [
    {"repeat": True}, {"cron_formula": "* * * * *"}, {"started_at": "now"},
    {"instruction": " "}, {"name": ""}, {"scheduled_at": None}, {"project_id": 2},
    {"repeat": True, "cron_formula": "0 9 * *"}, {"repeat": True, "cron_formula": "bad"},
]:
    reject("CreateTask", once | change)
reject("ReplaceTask", daily)
for cron in ["60 9 * * *", "0 24 * * *", "0 9 0 * *", "0 9 * 13 *", "*/0 * * * *", "* * * * 7"]:
    reject("CreateTask", daily | {"cron_formula": cron})
validator(schemas["CreateTask"]).validate(daily | {"cron_formula": "*/15 9-17 * 1,6 1-5"})
reject("ReplaceTask", daily | {"enabled": True, "scheduled_at": None})
for value in [
    idle | {"scheduled_at": None}, completed | {"scheduled_at": idle["scheduled_at"]},
    completed | {"repeat": True, "cron_formula": "* * * * *"},
    queued | {"enabled": False, "scheduled_at": None}, running | {"scheduled_at": None},
    {k: v for k, v in running.items() if k != "active_run_id"},
    completed | {"active_run_id": 10},
]:
    reject("Task", value)
for value in [
    runs[0] | {"instruction": "early"}, runs[1] | {"finished_at": runs[2]["finished_at"]},
    runs[2] | {"error": "failed"}, runs[3] | {"final_answer": "ok"},
    runs[4] | {"started_at": runs[1]["started_at"]},
    runs[8] | {"reason": "unknown"}, runs[8] | {"trigger": "manual"},
    {k: v for k, v in runs[9].items() if k != "scheduled_at"},
]:
    reject("Run", value)
for run in runs[2:]:
    reject("Run", {k: v for k, v in run.items() if k != "finished_at"})
print("Invalid inputs, Task states and Run combinations rejected")
