# Format selected .proto files from their top-level Buf workspace or module.
spec = {
    "api": 1,
    "name": "buf-format",
    "section": "format",
    "phase": "format",
    "files": ["**/*.proto"],
    "requires": ["buf.yaml", "buf.work.yaml"],
    "scope": "module",
    "options": {"args": "string-list"},
}

BUF_CONFIGS = ["**/buf.yaml", "**/buf.work.yaml"]
ISSUES_EXIT = 100  # Buf's exit code for formatting differences.

def top_level_dirs(configs):
    # Ancestors sort before descendants. Only look up whole path components
    # so directories like "api" and "api2" are independent.
    dirs = sorted({path.dir(f): True for f in configs}.keys())
    roots = {}
    for d in dirs:
        if containing_root(roots, d) == None:
            roots[d] = True
    return roots

def containing_root(roots, file):
    if "." in roots:
        return "."
    prefix = ""
    for part in file.split("/"):
        prefix = part if not prefix else prefix + "/" + part
        if prefix in roots:
            return prefix
    return None

def workspace_flags(target):
    # Git's inventory supplies configs excluded from the selection, including
    # ancestor workspaces above the working directory.
    configs = target.match(BUF_CONFIGS, source = "listed")
    configs += target.match(BUF_CONFIGS, source = "repo", rooted = True)
    roots = top_level_dirs(configs)
    active = {}
    for f in target.match(spec["files"], source = "repo", rooted = True):
        root = containing_root(roots, f)
        if root != None:
            active[root] = True

    # Discovery uses the full selection, while --path follows the changed
    # scope and keeps the order in which the target lists the files.
    flags = {}
    for f in target.match(spec["files"], rooted = True):
        root = containing_root(active, f)
        if root != None:
            rel = f if root == "." else f[len(root) + 1:]
            flags.setdefault(root, []).append("--path=" + path.native(rel))
    return flags

def commands(mode, config, target):
    flags = workspace_flags(target)
    base = ["format"] + config.strings("args") + (["-w"] if mode == "fix" else ["-d", "--exit-code"])
    runs = []
    for root in sorted(flags):
        dir = path.rel(path.join(".", target.repo_prefix), root)
        if dir == None:
            dir = root
        cmd = {"name": "buf", "args": base}
        name = "buf-format"
        if dir != ".":
            cmd["dir"] = path.native(dir)
            name += " (" + dir + ")"
        groups = batch(base, flags[root])
        if len(groups) > 1:
            cmd["batches"] = groups
        else:
            cmd["args"] = base + flags[root]
        runs.append({"name": name, "command": cmd, "dir": path.native(dir), "issues_exit": ISSUES_EXIT})
    return runs

def findings(stdout, stderr, output):
    return []
