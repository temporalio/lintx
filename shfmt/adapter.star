# Check or format the selected shell scripts with shfmt.

spec = {
    "api": 1,
    "name": "shfmt",
    "phase": "format",
    "files": ["**/*.sh", "**/*.bash"],
    "scope": "files",
    "options": {"args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments. Any printer flag makes shfmt ignore .editorconfig."}},
}

def commands(mode, config, target):
    # path.args also protects filenames beginning with a dash.
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    args = ["shfmt"] + config.options.args
    if mode == "fix":
        return [run(command(args + ["-w"], files = files))]
    cmd = command(args + ["-d"], files = files, unset = ["FORCE_COLOR"])
    return [run(cmd, exits = [1], diff = diff(report = True))]

def findings(stdout, stderr, output, config):
    return []

def validate(config):
    out = []
    for i, arg in enumerate(config.options.args):
        flag = arg.split("=", 1)[0]
        name = flag.removeprefix("--") if flag.startswith("--") else flag.removeprefix("-")
        if flag.startswith("-") and name in ("w", "write", "l", "list", "d", "diff", "f", "find"):
            out.append(error(path = "settings.args[%d]" % i, message = "onelint controls shfmt output"))
    return out
