# Check or format the selected shell scripts with shfmt.
load("onelint:filetool.star", "batched")

spec = {
    "api": 1,
    "name": "shfmt",
    "phase": "format",
    "files": ["**/*.sh"],
    "scope": "files",
    "options": {"args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."}},
}

def commands(mode, config, target):
    # path.args also protects filenames beginning with a dash.
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    args = config.options.args + (["-w"] if mode == "fix" else ["-d"])
    return [run(batched("shfmt", args, files), exits = [1])]


def findings(stdout, stderr, output):
    return []
