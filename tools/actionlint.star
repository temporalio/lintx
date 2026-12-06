# Check GitHub Actions workflows with actionlint.
spec = {
    "api": 1,
    "name": "actionlint",
    "section": "lint",
    "phase": "lint",
    "files": [".github/workflows/*.yml", ".github/workflows/*.yaml"],
    "scope": "files",
    "options": {"args": "string-list"},
    "inline_config": True,
}

def commands(mode, config, target):
    if mode != "check":
        return []
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    args = config.strings("args")
    if config.file:
        args = args + ["-config-file=" + config.file]
    args = args + ["-format={{json .}}"]
    cmd = {"name": "actionlint", "args": args}
    groups = batch(args, files)
    if len(groups) > 1:
        cmd["batches"] = groups
    else:
        cmd["args"] = args + files
    # Exit 1 also covers invalid configuration, so it needs a finding.
    return [{
        "command": cmd,
        "config": config.file,
        "from_stdout": True,
        "issues_exit": 1,
        "issues_need_findings": True,
    }]

def field(finding, key, default):
    value = finding.get(key)
    return default if value == None else value

def findings(stdout, stderr, output):
    out = []
    # Each command batch writes its own JSON array or null.
    for report in json_stream(stdout):
        if report == None:
            continue
        if type(report) != "list":
            fail("actionlint report must be a JSON array")
        for finding in report:
            if finding == None:
                finding = {}
            if type(finding) != "dict":
                fail("actionlint finding must be a JSON object")
            out.append({
                "file": field(finding, "filepath", ""),
                "line": field(finding, "line", 0),
                "col": field(finding, "column", 0),
                "rule": field(finding, "kind", ""),
                "message": field(finding, "message", ""),
            })
    return out

def validate(options):
    errors = []
    for i, arg in enumerate(options.get("args", [])):
        if arg.split("=", 1)[0] in ["-format", "--format"]:
            errors.append({"path": "settings.args[%d]" % i, "message": "-format is set by onelint"})
    return errors
