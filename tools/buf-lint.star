spec = {
    "api": 1,
    "name": "buf-lint",
    "section": "lint",
    "phase": "lint",
    "scope": "module",
    "files": ["**/*.proto"],
    "requires": ["buf.yaml", "buf.work.yaml"],
    # Buf reads its own config. Pass repeated --path or an alternate --config in args.
    "options": {"args": "string-list"},
    "policy": {"blocking": {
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
    dir = path.rel(path.join(".", prefix), root)
    if dir == None:
        dir = root
    command = {"name": "buf", "args": args}
    name = spec["name"]
    if dir != ".":
        command["dir"] = path.native(dir)
        name += " (" + dir + ")"
    return {
        "name": name,
        "command": command,
        "dir": path.native(dir),
        "from_stdout": True,
        "issues_exit": 100,
    }

def commands(mode, config, target):
    if mode == "fix":
        return []
    protos = target.match(spec["files"], source = "repo", rooted = True)
    changed = target.changed_repo != None
    if changed:
        # Any remaining proto can import a deleted file, even if it was excluded.
        protos += target.match(spec["files"], source = "listed")
        changes = target.match(spec["files"], source = "changed_paths", rooted = True)
    roots = [root for root in _roots(target) if _has_file(root, protos) and (not changed or _has_file(root, changes))]
    if not roots:
        return []
    args = ["lint"] + config.strings("args") + ["--error-format=json"]
    return [_run(root, target.repo_prefix, args) for root in roots]

def findings(stdout, stderr, output):
    # Buf emits one object per line. Preserve the report line on decode errors.
    out = []
    for index, line in enumerate(stdout.split("\n")):
        line = line.strip()
        if not line:
            continue
        finding = json.decode(line, default = False)
        if finding != None and type(finding) != "dict":
            fail("reading buf lint output, line %d: expected a JSON object" % (index + 1))
        fields = {key: value for key, value in (finding or {}).items() if value != None}
        out.append({
            "file": fields.get("path", ""),
            "line": fields.get("start_line", 0),
            "col": fields.get("start_column", 0),
            "rule": fields.get("type", ""),
            "message": fields.get("message", ""),
        })
    return out
