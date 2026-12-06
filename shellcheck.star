# ShellCheck checks selected .sh files. With no shell override, ShellCheck
# determines each script's dialect from its shebang or shell directive.
spec = {
    "api": 1,
    "name": "shellcheck",
    "section": "lint",
    "phase": "lint",
    "scope": "files",
    "files": ["**/*.sh"],
    "options": {
        "args": "string-list",
        "shell": "string",
        "severity": "string",
    },
}

def validate(options):
    problems = []
    if options.get("shell", "") not in ("", "sh", "bash", "dash", "ksh", "busybox"):
        problems.append({"path": "settings.shell", "message": "expected sh, bash, dash, ksh, or busybox"})
    if options.get("severity", "") not in ("", "error", "warning", "info", "style"):
        problems.append({"path": "settings.severity", "message": "expected error, warning, info, or style"})
    return problems

def commands(mode, config, target):
    if mode != "check":
        return []
    files = path.args(target.match(spec["files"]))
    if not files:
        return []

    args = config.strings("args")
    for key in ("shell", "severity"):
        value = config.string(key)
        if value:
            args.extend(["--" + key, value])

    # The report parser expects json1. Set the format after user flags.
    args.append("--format=json1")
    batches = batch(args, files)
    command = {"name": "shellcheck", "args": args}
    if len(batches) > 1:
        command["batches"] = batches
    else:
        command["args"] = args + files

    # Exit 1 counts as findings only when a report contains comments.
    return [{"command": command, "from_stdout": True, "issues_exit": 1, "issues_need_findings": True}]

def findings(stdout, stderr, output):
    found = []
    # Each command batch emits its own json1 object.
    for report in json_stream(stdout):
        if report == None:
            continue
        comments = report.get("comments")
        if comments == None:
            continue
        if type(comments) != "list":
            fail("comments must be a list")
        for comment in comments:
            found.append(_finding({} if comment == None else comment))
    return found

def _finding(comment):
    code = _field(comment, "code", 0)
    if type(code) != "int":
        fail("comment code must be an integer")
    return {
        "file": _field(comment, "file", ""),
        "line": _field(comment, "line", 0),
        "col": _field(comment, "column", 0),
        "rule": "SC%d" % code,
        "message": _field(comment, "message", ""),
    }

def _field(comment, key, default):
    value = comment.get(key)
    return default if value == None else value
