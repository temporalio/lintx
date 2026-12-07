# Format selected .proto files from their top-level Buf workspace or module.
spec = {
    "api": 1,
    "name": "buf-format",
    "phase": "format",
    "files": ["**/*.proto"],
    "requires": ["buf.yaml", "buf.work.yaml"],
    "scope": "module",
    "options": {"args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."}},
}

_CONFIG_GLOBS = ["**/buf.yaml", "**/buf.work.yaml"]
_ISSUES_EXIT = 100  # Buf's exit code for formatting differences.

def _top_level_dirs(configs):
    # Ancestors sort before descendants. Only look up whole path components
    # so directories like "api" and "api2" are independent.
    dirs = sorted({path.dir(f): True for f in configs}.keys())
    roots = {}
    for d in dirs:
        if _root(roots, d) == None:
            roots[d] = True
    return roots

def _root(roots, file):
    return ([root for root in roots if root == file or path.within(root, file)] + [None])[0]

def _workspace_flags(target):
    # Git's inventory supplies configs excluded from the selection, including
    # ancestor workspaces above the working directory.
    configs = target.match(_CONFIG_GLOBS, source = "listed")
    configs += target.match(_CONFIG_GLOBS, source = "repo", rooted = True)
    roots = _top_level_dirs(configs)
    active = {}
    for f in target.match(spec["files"], source = "repo", rooted = True):
        root = _root(roots, f)
        if root != None:
            active[root] = True

    # Discovery uses the full selection, while --path follows the changed
    # scope and keeps the order in which the target lists the files.
    flags = {}
    for f in target.match(spec["files"], rooted = True):
        root = _root(active, f)
        if root != None:
            rel = f if root == "." else f[len(root) + 1:]
            flags.setdefault(root, []).append("--path=" + path.native(rel))
    return flags

def commands(mode, config, target):
    flags = _workspace_flags(target)
    base = ["format"] + config.options.args + (["-w"] if mode == "fix" else ["-d", "--exit-code"])
    out = []
    for root in sorted(flags):
        dir = path.native(path.rel(path.join(".", target.repo_prefix), root))
        cmd = command(["buf"] + base, files = flags[root], dir = dir)

        # In check mode, a proto compile error exits 100 like a difference and is reported as a finding.
        out.append(run(cmd, qualifier = "(" + dir + ")" if dir != "." else "", exits = [_ISSUES_EXIT]))
    return out

def findings(stdout, stderr, output, config):
    return []

def validate(config):
    out = []
    for i, arg in enumerate(config.options.args):
        flag = arg.split("=", 1)[0]
        short = flag[1:2] if flag.startswith("-") and not flag.startswith("--") else ""
        if short in ("w", "d", "o") or flag in ("--write", "--diff", "--output", "--exit-code"):
            out.append(error(path = "settings.args[%d]" % i, message = "onelint controls buf format output"))
    return out
