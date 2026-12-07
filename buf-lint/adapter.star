spec = {
    "api": 1,
    "name": "buf-lint",
    "phase": "lint",
    "files": ["**/*.proto"],
    "requires": ["buf.yaml", "buf.work.yaml"],
    "scope": "module",
    # Buf reads its own config. Pass repeated --path or an alternate --config in args.
    "options": {"args": {"type": "string-list", "default": [], "doc": "Extra command-line arguments."}},
    "findings": {"blocking": {
        "rule": "COMPILE",
        "excluded_note": " (in an excluded file, but it stops buf from checking the module)",
        "unowned_note": " (in a file that onelint does not own, but it stops buf from checking the module)",
    }},
}

_CONFIG_GLOBS = ["**/buf.yaml", "**/buf.work.yaml"]

def _has_file(root, files):
    for file in files:
        if path.within(root, file):
            return True
    return False

def _roots(target):
    # Git's inventory includes configs that selection left out or that live above the work dir.
    configs = target.match(_CONFIG_GLOBS, source = "listed") + target.match(_CONFIG_GLOBS, source = "repo", rooted = True)
    dirs = {path.dir(file): True for file in configs}
    return [dir for dir in sorted(dirs) if not _has_parent(dir, dirs)]

def _has_parent(dir, dirs):
    # A workspace owns its nested module configs.
    for parent in dirs:
        if parent != dir and path.within(parent, dir):
            return True
    return False

def _run(root, prefix, args):
    dir = path.native(path.rel(path.join(".", prefix), root))
    cmd = command(["buf"] + args, dir = dir)
    return run(cmd, qualifier = "(" + dir + ")" if dir != "." else "", report = "stdout", exits = [100], needs_findings = True)

def commands(mode, config, target):
    protos = target.match(spec["files"], source = "repo", rooted = True)
    changes = None
    if target.changed_repo != None:
        # Any remaining proto can import a deleted file, even if it was excluded.
        protos += target.match(spec["files"], source = "listed")
        changes = target.match(spec["files"], source = "changed_paths", rooted = True)
    roots = [root for root in _roots(target) if _has_file(root, protos) and (changes == None or _has_file(root, changes))]
    if not roots:
        return []
    args = ["lint"] + config.options.args + ["--error-format=json"]
    return [_run(root, target.repo_prefix, args) for root in roots]

def findings(stdout, stderr, output, config):
    # Buf emits one object per line.
    out = []
    for item in json_stream(stdout):
        if type(item) != "dict":
            fail("reading buf lint output: expected a JSON object")
        out.append(finding(
            file = item.get("path", ""),
            line = item.get("start_line", 0),
            col = item.get("start_column", 0),
            rule = item.get("type", ""),
            message = item.get("message", ""),
        ))
    return out
