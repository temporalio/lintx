# Check GitHub Actions workflows with actionlint.
load("onelint:filetool.star", "batched")

spec = {
    "api": 1,
    "name": "actionlint",
    "phase": "lint",
    "files": [".github/workflows/*.yml", ".github/workflows/*.yaml"],
    "scope": "files",
    "options": {"args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."}},
    "inline_config": True,
}

def commands(mode, config, target):
    if mode != "check":
        return []
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    args = config.options.args
    if config.file:
        args = args + ["-config-file=" + config.file]
    args = args + ["-format={{json .}}"]
    cmd = batched("actionlint", args, files)
    # Exit 1 also covers invalid configuration, so it needs a finding.
    return [run(cmd, config = config.file, report = "stdout", exits = [1], needs_findings = True)]


def field(item, key, default):
    value = item.get(key)
    return default if value == None else value

def findings(stdout, stderr, output):
    out = []
    # Each command batch writes its own JSON array or null.
    for report in json_stream(stdout):
        if report == None:
            continue
        if type(report) != "list":
            fail("actionlint report must be a JSON array")
        for item in report:
            if item == None:
                item = {}
            if type(item) != "dict":
                fail("actionlint finding must be a JSON object")
            out.append(finding(
                file = field(item, "filepath", ""),
                line = field(item, "line", 0),
                col = field(item, "column", 0),
                rule = field(item, "kind", ""),
                message = field(item, "message", ""),
            ))
    return out

def validate(options):
    errors = []
    for i, arg in enumerate(options.get("args", [])):
        if arg.split("=", 1)[0] in ["-format", "--format"]:
            errors.append(error(path = "settings.args[%d]" % i, message = "-format is set by onelint"))
    return errors
