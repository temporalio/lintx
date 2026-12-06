spec = {
    "api": 1,
    "name": "hadolint",
    "section": "lint",
    "phase": "lint",
    "scope": "files",
    "files": ["**/Dockerfile", "**/Dockerfile.*", "**/*.Dockerfile"],
    # BuildKit's ignore file can share the Dockerfile's name.
    "skips": ["**/*.dockerignore"],
    "options": {"args": "string-list"},
}

def commands(mode, config, target):
    if mode == "fix":
        return []
    files = path.args(target.match(spec["files"], spec["skips"]))
    if not files:
        return []
    args = config.strings("args") + ["--format=json"]
    batches = batch(args, files)
    command = {"name": "hadolint", "args": args}
    if len(batches) > 1:
        command["batches"] = batches
    else:
        command["args"] = args + files
    return [{
        "command": command,
        "from_stdout": True,
        "issues_exit": 1,
        # Invalid configuration can also exit 1.
        "issues_need_findings": True,
    }]

def _finding(item):
    if item != None and type(item) != "dict":
        fail("reading hadolint output: expected a JSON finding object")
    fields = {key: value for key, value in (item or {}).items() if value != None}
    return {
        "file": fields.get("file", ""),
        "line": fields.get("line", 0),
        "col": fields.get("column", 0),
        "rule": fields.get("code", ""),
        "message": fields.get("message", ""),
    }

def findings(stdout, stderr, output):
    # Each batch emits a separate JSON array on the same stdout stream.
    out = []
    for report in json_stream(stdout):
        if report == None:
            continue
        if type(report) != "list":
            fail("reading hadolint output: expected a JSON array")
        out.extend([_finding(item) for item in report])
    return out
