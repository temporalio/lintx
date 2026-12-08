# Check GitHub Actions workflows with actionlint.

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
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    flags = ["-config-file=" + config.file] if config.file else []
    args = config.options.args + flags + ["-format={{json .}}"]
    cmd = command(["actionlint"] + args, files = files)

    # Exit 1 means problems were printed. Exits 2 and 3 indicate usage and fatal errors,
    # including invalid configuration.
    return [run(cmd, report = "stdout", exits = [1], needs_findings = True)]

def findings(stdout, stderr, output, config):
    out = []

    # Each command batch writes its own JSON array or null.
    for report in json_stream(stdout):
        if report != None and type(report) != "list":
            fail("reading actionlint output: expected a JSON array")
        for item in report or []:
            if type(item) != "dict":
                fail("reading actionlint output: expected a JSON object")
            out.append(finding(
                file = item.get("filepath", ""),
                line = item["line"],
                col = item["column"],
                rule = item["kind"],
                message = item["message"],
                source = item.get("snippet", "").splitlines(),
            ))
    return out

def validate(config):
    out = []
    for i, arg in enumerate(config.options.args):
        flag = arg.split("=", 1)[0]
        if flag in ("-format", "--format"):
            out.append(error(path = "settings.args[%d]" % i, message = "-format is set by onelint"))
        elif flag in ("-init-config", "--init-config", "-version", "--version"):
            out.append(error(path = "settings.args[%d]" % i, message = flag + " prevents actionlint from checking workflows"))
    return out
