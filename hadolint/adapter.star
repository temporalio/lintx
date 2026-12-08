_LEVELS = {"style": 0, "info": 1, "warning": 2, "error": 3}

spec = {
    "api": 1,
    "name": "hadolint",
    "phase": "lint",
    "files": ["**/Dockerfile", "**/Dockerfile.*", "**/*.Dockerfile", "**/Containerfile"],
    "scope": "files",
    "options": {
        "args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."},
        "threshold": {"type": "string", "default": "style", "doc": "Lowest level to report: style, info, warning, or error."},
    },
    # BuildKit's ignore file can share the Dockerfile's name.
    "skips": ["**/*.dockerignore"],
}

def commands(mode, config, target):
    files = path.args(target.match(spec["files"], spec["skips"]))
    if not files:
        return []
    threshold = config.options.threshold

    # Hadolint still prints every level. Match its exit status to the filter below.
    flags = ["--failure-threshold=" + threshold] if threshold != "style" else []
    args = config.options.args + flags + ["--format=json"]
    cmd = command(["hadolint"] + args, files = files)

    # Invalid configuration can also exit 1.
    return [run(cmd, report = "stdout", exits = [1], needs_findings = True)]

def findings(stdout, stderr, output, config):
    # Each batch emits a separate JSON array on the same stdout stream.
    out = []
    minimum = _LEVELS[config.options.threshold]
    for report in json_stream(stdout):
        if report != None and type(report) != "list":
            fail("reading hadolint output: expected a JSON array")
        for item in report or []:
            if _LEVELS.get(item.get("level"), 0) < minimum:
                continue
            out.append(finding(
                file = item.get("file", ""),
                line = item.get("line", 0),
                col = item.get("column", 0),
                rule = item.get("code", ""),
                message = item.get("message", ""),
            ))
    return out

def validate(config):
    out = []
    if config.options.threshold not in _LEVELS:
        out.append(error(path = "settings.threshold", message = "expected style, info, warning, or error"))
    for i, arg in enumerate(config.options.args):
        flag = arg.split("=", 1)[0]
        if flag in ("--failure-threshold", "-failure-threshold", "--no-fail", "-no-fail") or flag.startswith("-t"):
            out.append(error(
                path = "settings.args[%d]" % i,
                message = "use settings.threshold to filter findings. onelint counts every reported finding regardless of the exit code",
            ))
    return out
