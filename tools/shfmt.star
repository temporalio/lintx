# Check or format the selected shell scripts with shfmt.
spec = {
    "api": 1,
    "name": "shfmt",
    "section": "format",
    "phase": "format",
    "files": ["**/*.sh"],
    "scope": "files",
    "options": {"args": "string-list"},
}

def commands(mode, config, target):
    # path.args also protects filenames beginning with a dash.
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    args = config.strings("args") + (["-w"] if mode == "fix" else ["-d"])
    cmd = {"name": "shfmt", "args": args}
    groups = batch(args, files)
    if len(groups) > 1:
        cmd["batches"] = groups
    else:
        cmd["args"] = args + files
    return [{"command": cmd}]

def findings(stdout, stderr, output):
    return []
