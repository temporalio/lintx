# ShellCheck checks selected .sh and .bash files. With no shell override,
# ShellCheck determines each script's dialect from its shebang or shell directive.

spec = {
    "api": 1,
    "name": "shellcheck",
    "phase": "lint",
    "files": ["**/*.sh", "**/*.bash"],
    "scope": "files",
    "options": {
        "args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."},
        "shell": {"type": "string", "default": "", "doc": "Shell dialect override."},
        "severity": {"type": "string", "default": "", "doc": "Minimum severity to report."},
    },
}

def validate(config):
    out = []
    if config.options.shell not in ("", "sh", "bash", "dash", "ksh", "busybox"):
        out.append(error(path = "settings.shell", message = "expected sh, bash, dash, ksh, or busybox"))
    if config.options.severity not in ("", "error", "warning", "info", "style"):
        out.append(error(path = "settings.severity", message = "expected error, warning, info, or style"))
    return out

def commands(mode, config, target):
    files = path.args(target.match(spec["files"]))
    if not files:
        return []

    args = list(config.options.args)
    if config.options.shell:
        args.extend(["--shell", config.options.shell])
    if config.options.severity:
        args.extend(["--severity", config.options.severity])

    # The report parser expects json1. Set the format after user flags.
    args.append("--format=json1")
    cmd = command(["shellcheck"] + args, files = files)

    # Exit 1 counts as findings only when a report contains comments.
    return [run(cmd, report = "stdout", exits = [1], needs_findings = True)]

def findings(stdout, stderr, output, config):
    out = []

    # Each command batch emits its own json1 object.
    for report in json_stream(stdout):
        if report == None:
            continue
        comments = report.get("comments")
        if comments == None:
            continue
        if type(comments) != "list":
            fail("reading shellcheck output: expected a JSON comments array")
        for comment in comments:
            out.append(finding(
                file = comment.get("file", ""),
                line = comment.get("line", 0),
                col = comment.get("column", 0),
                rule = "SC%d" % comment.get("code", 0),
                message = comment.get("message", ""),
            ))
    return out
