# Format selected Starlark files with buildifier.
spec = {
    "api": 1,
    "name": "buildifier",
    "phase": "format",
    "files": ["**/*.star"],
    "scope": "files",
    "options": {"args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."}},
}

def commands(mode, config, target):
    files = path.args(target.match(spec["files"]))
    if not files:
        return []
    args = ["buildifier", "-type=bzl", "-config=off"]
    extra = config.options.args + ["--"]
    if mode == "fix":
        return [run(command(args + ["-mode=fix"] + extra, files = files))]
    cmd = command(args + ["-mode=check"] + extra, files = files)

    # Onelint renders parsed findings for report runs. Buildifier writes its report to stderr.
    return [run(cmd, report = "stdout", exits = [4], needs_findings = True)]

def findings(stdout, stderr, output, config):
    out = []
    suffix = " # reformat"
    for line in stderr.splitlines():
        if not line:
            continue

        # A later format difference can overwrite the exit status of a syntax error.
        if not line.endswith(suffix):
            fail("buildifier could not check the selected files")
        out.append(finding(file = line.removesuffix(suffix), message = "File needs reformatting."))
    return out

def validate(config):
    out = []
    for i, arg in enumerate(config.options.args):
        flag = arg.split("=", 1)[0]
        name = flag.removeprefix("--") if flag.startswith("--") else flag.removeprefix("-")
        if flag.startswith("-") and (flag == "--" or name in (
            "mode",
            "d",
            "diff_command",
            "multi_diff",
            "lint",
            "warnings",
            "type",
            "path",
            "format",
            "v",
            "r",
            "config",
            "h",
            "help",
            "version",
        )):
            out.append(error(path = "settings.args[%d]" % i, message = "onelint controls buildifier mode and output"))
    return out
