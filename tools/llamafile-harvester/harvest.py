#!/usr/bin/env python3
"""
llamafile-harvester — HuggingFace llamafile model registry builder.

Queries the HuggingFace Hub API for all models tagged 'llamafile',
collects sibling .llamafile files, deduplicates by model, and writes the
model registries kdeps publishes as versioned assets:
assets/models/llamafile.yaml and assets/models/gguf.yaml.
A registry whose entries changed gets its patch version bumped (published
versions are immutable); an unchanged registry is left as is.

Usage:
    python3 harvest.py                          # print the registries to stdout
    python3 harvest.py --write                  # overwrite the registry files
    python3 harvest.py --write --output <dir>   # write into another directory
    python3 harvest.py --write --gguf           # GGUF + Chinese labs (default with --gguf)
    python3 harvest.py --write --gguf --no-chinese-labs  # GGUF only, no lab pass

Chinese AI labs (DeepSeek, Qwen, Yi, GLM, InternLM, Kimi, …) are harvested into
the GGUF registry when --gguf is set (use --no-chinese-labs to skip). Nightly CI
must pass --gguf so labs stay in the daily crop.

Requirements:
    huggingface_hub >= 0.20
      pip install huggingface_hub

Authentication:
    The official huggingface_hub client reads HF_TOKEN env var and
    ~/.cache/huggingface/token automatically. To access gated models:
      export HF_TOKEN=hf_...
    or: huggingface-cli login
    (the token is never stored or managed by kdeps)
"""

import argparse
import json
import os
import re
import subprocess
import sys
from collections import OrderedDict

HERE = os.path.dirname(os.path.abspath(__file__))
MODELS_DIR = os.path.normpath(os.path.join(HERE, "..", "..", "assets", "models"))

try:
    from huggingface_hub import HfApi
except ImportError:  # the harvest needs it; the tests of the helpers do not
    HfApi = None


def new_hf_api():
    """The HuggingFace client, or exit 1 with the install command."""
    if HfApi is None:
        print(
            "error: huggingface_hub is not installed.\n"
            "  pip install huggingface_hub\n"
            "  or run from the project root: make harvest-llamafiles",
            file=sys.stderr,
        )
        sys.exit(1)
    return HfApi()


def yaml_line(k, v, indent=4):
    """Format a YAML key-value line with proper indentation."""
    return " " * indent + f"{k}: {v}"


def yaml_str(value):
    """Quote a string value for YAML (double-quoted with escapes)."""
    escaped = str(value).replace("\\", "\\\\").replace('"', '\\"')
    return f'"{escaped}"'


# Quantizations that are too large to be useful defaults; never harvested.
# "mmproj" files are multimodal projector companions for a vision model's
# main GGUF, not standalone servable models -- llama-server exits immediately
# if pointed at one directly. Their filenames otherwise pass every other
# harvest filter (family/params/quant regexes all match), so they must be
# excluded explicitly.
SKIP_QUANT_MARKERS = (".BF16", "-BF16", ".F16", "-F16", ".F32", "-F32", "mmproj")

# HF pipeline_tag values that mean "not a text-generation chat model" even when
# the repo name matches a chat family's naming convention (e.g. the ASR repo
# "handy-computer/Qwen3-ASR-1.7B-gguf" contains "qwen" and would otherwise win
# the "qwen3:1.7b" alias by download count over the real chat GGUF). kdeps
# serves harvested models through a chat/completion API, so anything tagged as
# ASR, TTS, vision, or embedding-only can never actually work there.
NON_CHAT_PIPELINE_TAGS = frozenset({
    "automatic-speech-recognition",
    "text-to-speech",
    "audio-classification",
    "audio-to-audio",
    "voice-activity-detection",
    "image-classification",
    "image-segmentation",
    "object-detection",
    "image-to-text",
    "text-to-image",
    "image-to-image",
    "video-classification",
    "depth-estimation",
    "feature-extraction",
    "sentence-similarity",
    "token-classification",
    "fill-mask",
    "zero-shot-classification",
    "zero-shot-image-classification",
    "question-answering",
    "text-classification",
})

# Chinese AI labs to include in the daily GGUF harvest.
# Each entry is (name_filter, search_query) — name_filter is a case-insensitive
# substring matched against modelId; search_query finds GGUF variants on HF.
CHINESE_AI_LABS = [
    # (name_filter on modelId, HF search query)
    ("deepseek", "deepseek gguf"),
    ("qwen", "qwen gguf"),
    ("yi-", "yi gguf"),
    ("yi/", "01-ai yi gguf"),  # 01-ai/Yi-* repos
    ("glm", "glm gguf"),
    ("chatglm", "chatglm gguf"),
    ("internlm", "internlm gguf"),
    ("kimi", "kimi gguf"),
    ("moonshot", "moonshot gguf"),
    ("step-", "stepfun gguf"),
    ("stepfun", "stepfun gguf"),
    ("hunyuan", "hunyuan gguf"),
    ("baichuan", "baichuan gguf"),
    ("minimax", "minimax gguf"),
    ("ernie", "ernie gguf"),
    ("bge", "bge gguf"),
]

GGUF_QUANT_RE = re.compile(r"[.-](Q\d+(?:_[A-Z0-9]+)*)\.gguf$")
QUANT_RE = re.compile(r"[.-](Q\d+(?:_[A-Z0-9]+)*)\.llamafile$")
# The letters after the version are part of the family: Qwen3Guard is a safety
# classifier and Qwen3VL a vision model, and "qwen3" must name neither.
FAMILY_RE = re.compile(r"^([A-Za-z]+)[-_.]?v?(\d+(?:\.\d+)?)([A-Za-z]{2,})?")
PARAMS_RE = re.compile(r"[-.](\d+(?:\.\d+)?)[bB](?=[-.]|$)")


# Files next to a model that cannot serve a chat alone: draft models for
# speculative decoding.
HELPER_RE = re.compile(r"(?:^|[-_./])(?:dflash|draft|eagle)\d*(?=[-_./]|$)", re.I)

# A model that somebody changed, merged or distilled from another one. An
# alias such as "qwen3.5:9b" names it only when there is no original.
DERIVATIVE_RE = re.compile(
    r"uncensored|unslop|abliterat|heretic|derestrict|distill|destill|merge|healed|pruned|reap"
    r"|brainstorm|megabrain"
    r"|.(?:kimi|minimax|glm|opus|sonnet|fable|gemini|gpt)[-_\d.]",
    re.I,
)


def is_derivative(variant):
    return bool(DERIVATIVE_RE.search(variant["filename"].rsplit("/", 1)[-1])
                or DERIVATIVE_RE.search(variant["repo"].split("/", 1)[-1]))


def is_better(new, old):
    """Whether new takes the alias of old: an original before a derivative,
    then a file at the top of its repo (a folder has other builds), then the
    one with more downloads."""
    def rank(v):
        return is_derivative(v), "/" in v["filename"], -(v["downloads"] or 0)

    return old is None or rank(new) < rank(old)


def merge_by_base(target, source):
    """Add the variants of source to target. Each alias keeps the best file."""
    for base_alias, variants in source.items():
        mine = target.setdefault(base_alias, OrderedDict())
        for quant, v in variants.items():
            if is_better(v, mine.get(quant)):
                mine[quant] = v


def parse_filename(rfilename, quant_re):
    """Derive (base_alias, family_alias, quant, params, version) from a
    llamafile or GGUF filename. A folder in front is not part of the name."""
    if HELPER_RE.search(rfilename):
        return None
    rfilename = rfilename.rsplit("/", 1)[-1]
    quant_match = quant_re.search(rfilename)
    if not quant_match:
        return None
    quant = quant_match.group(1)

    stem = rfilename[: quant_match.start()]
    if stem.startswith("Meta-"):
        stem = stem[len("Meta-"):]

    family_match = FAMILY_RE.match(stem)
    if not family_match:
        return None
    family, version = family_match.group(1).lower(), family_match.group(2)
    family_alias = f"{family}{version}{(family_match.group(3) or '').lower()}"

    params_match = PARAMS_RE.search(stem)
    if not params_match:
        return None
    params = params_match.group(1)
    base_alias = f"{family_alias}:{params.lower()}b"
    params_label = f"{params.upper()}B"

    return base_alias, family_alias, quant, params_label, version


def parse_llamafile_name(rfilename):
    return parse_filename(rfilename, QUANT_RE)


def parse_gguf_name(rfilename):
    return parse_filename(rfilename, GGUF_QUANT_RE)


def quant_suffix(quant):
    """Map a GGUF quantization name to the alias suffix, e.g. Q4_K_M -> q4."""
    major = re.match(r"Q(\d+)", quant)
    return f"q{major.group(1)}" if major else quant.lower()


def quant_sort_key(quant):
    """Sort key preferring Q4 as the default, then ascending quant size."""
    major = re.match(r"Q(\d+)", quant)
    n = int(major.group(1)) if major else 99
    return (n != 4, n)


def _harvest_by_extension(candidates, api, args, extension, quant_re, parse_fn, limit=None):
    """Harvest models with a given file extension from HuggingFace.
    Returns {base_alias: {quant: variant}} (see merge_by_base, _build_entries).

    limit: max candidates to process. Defaults to args.limit. Pass 0 or a
    negative value to process every candidate (used for llmfit seeding).
    """
    if limit is None:
        limit = args.limit
    pool = candidates if limit is not None and limit <= 0 else candidates[:limit]

    seen_model_ids = set()
    by_base = OrderedDict()
    for m in pool:
        model_id = getattr(m, "modelId", None) or getattr(m, "id", None) or ""
        if not model_id or model_id in seen_model_ids:
            continue
        seen_model_ids.add(model_id)

        try:
            info = api.model_info(model_id, files_metadata=True)
        except Exception:
            continue

        downloads = getattr(m, "downloads", None) or 0
        pipeline_tag = getattr(m, "pipeline_tag", None) or getattr(info, "pipeline_tag", None) or ""
        if pipeline_tag in NON_CHAT_PIPELINE_TAGS:
            continue
        for s in info.siblings:
            if not s.rfilename.endswith(extension):
                continue
            if any(x in s.rfilename for x in SKIP_QUANT_MARKERS):
                continue
            parsed = parse_fn(s.rfilename)
            if not parsed:
                continue
            base_alias, family_alias, quant, params_label, version = parsed
            variant = {
                "family_alias": family_alias,
                "quant": quant,
                "params": params_label,
                "version": version,
                "url": f"https://huggingface.co/{model_id}/resolve/main/{s.rfilename}",
                "size_bytes": s.size or 0,
                "sha256": lfs_sha256(s),
                "downloads": downloads,
                "pipeline_tag": pipeline_tag,
                "filename": s.rfilename,
                "repo": model_id,
            }
            merge_by_base(by_base, {base_alias: {quant: variant}})

    return by_base


def lfs_sha256(sibling):
    """The sha256 HuggingFace stores for an LFS file, or "" when it has none.

    huggingface_hub gives lfs as an object (BlobLfsInfo) or, in older
    versions, as a dict. kdeps checks the download against this value.
    """
    lfs = getattr(sibling, "lfs", None)
    if lfs is None:
        return ""
    value = lfs.get("sha256") if isinstance(lfs, dict) else getattr(lfs, "sha256", None)
    value = (value or "").lower()
    if len(value) != 64 or any(c not in "0123456789abcdef" for c in value):
        return ""
    return value


class _SeedModel:
    """Minimal HF model stand-in for seeding harvest from known repo ids."""

    def __init__(self, model_id, downloads=0, pipeline_tag=""):
        self.modelId = model_id
        self.downloads = downloads
        self.pipeline_tag = pipeline_tag


def load_llmfit_gguf_repos():
    """Return HuggingFace repo ids from `llmfit fit --json` gguf_sources.

    Returns an empty list when llmfit is not installed or fails. Seeding the
    GGUF harvest from llmfit keeps the catalog scoreable in the model picker.
    """
    try:
        out = subprocess.check_output(
            ["llmfit", "fit", "--json"],
            stderr=subprocess.DEVNULL,
            timeout=60,
        )
        data = json.loads(out)
    except (OSError, subprocess.SubprocessError, json.JSONDecodeError, ValueError):
        return []
    repos = []
    seen = set()
    for m in data.get("models") or []:
        for src in m.get("gguf_sources") or []:
            repo = (src.get("repo") or "").strip()
            if repo and repo not in seen:
                seen.add(repo)
                repos.append(repo)
    return repos


def _build_entries(by_base):
    """Convert a by_base dict into a flat entry list with family aliases."""
    entries = []
    family_smallest = {}
    for base_alias, variants in by_base.items():
        by_suffix = {}
        for quant, v in variants.items():
            suffix = quant_suffix(quant)
            best = by_suffix.get(suffix)
            if best is None or (is_derivative(v), quant_preference(quant)) < (
                    is_derivative(best), quant_preference(best["quant"])):
                by_suffix[suffix] = v

        # The default is an original when there is one, then Q4.
        quants = [v["quant"] for v in sorted(
            by_suffix.values(), key=lambda v: (is_derivative(v), quant_sort_key(v["quant"])))]
        default_variant = by_suffix[quant_suffix(quants[0])]

        entries.append(make_entry(base_alias, default_variant))
        for quant in quants:
            entries.append(make_entry(f"{base_alias}-{quant_suffix(quant)}", by_suffix[quant_suffix(quant)]))

        params_sort = float(default_variant["params"][:-1]) if default_variant["params"] else 0.0
        family = default_variant["family_alias"]
        if family != base_alias:
            best = family_smallest.get(family)
            rank = (is_derivative(default_variant), params_sort)
            if best is None or rank < best[0]:
                family_smallest[family] = (rank, base_alias, default_variant)

    for family, (_, base_alias, variant) in family_smallest.items():
        entries.insert(0, make_entry(family, variant, note=" [default]"))
    return entries


def quant_preference(quant):
    """Rank quants that share an alias suffix (e.g. Q4_K_M vs Q4_0 -> q4).
    Lower is better; K_M sub-variants are the conventional default."""
    order = ["_K_M", "_K", "_0", "_K_S", "_K_L", "_1"]
    suffix = quant[re.match(r"Q\d+", quant).end():] if re.match(r"Q\d+", quant) else quant
    return order.index(suffix) if suffix in order else len(order)


def make_entry(alias, v, note=""):
    title = v["filename"].rsplit(".", 1)[0]
    desc = f"{title}{note}"
    return OrderedDict([
        ("alias", alias),
        ("description", desc),
        ("url", v["url"]),
        ("quantization", v["quant"]),
        ("size_bytes", v["size_bytes"]),
        ("sha256", v.get("sha256", "")),
        ("llama_version", v["version"]),
        ("params", v["params"]),
        ("downloads", v["downloads"]),
        ("pipeline_tag", v["pipeline_tag"]),
        ("filename", v["filename"]),
        ("repo", v["repo"]),
    ])


def yaml_entry_lines(entry):
    # No pipeline_tag line when HuggingFace has no tag: an empty value means nothing.
    tag = [f"    pipeline_tag: {yaml_str(entry['pipeline_tag'])}"] if entry["pipeline_tag"] else []
    # No sha256 line when HuggingFace has no LFS hash for the file.
    sha = [f"    sha256: {yaml_str(entry['sha256'])}"] if entry.get("sha256") else []
    return [
        f"  - alias: {yaml_str(entry['alias'])}",
        f"    description: {yaml_str(entry['description'])}",
        f"    url: {yaml_str(entry['url'])}",
        f"    quantization: {yaml_str(entry['quantization'])}",
        f"    size_bytes: {entry['size_bytes']}",
        *sha,
        f"    llama_version: {yaml_str(entry['llama_version'])}",
        f"    params: {yaml_str(entry['params'])}",
        f"    downloads: {entry['downloads']}",
        *tag,
        f"    filename: {yaml_str(entry['filename'])}",
        f"    repo: {yaml_str(entry['repo'])}",
        "",
    ]


REGISTRY_HEADER = (
    "# {title} model registry: aliases usable in model: fields and /model.\n"
    "# Generated by tools/llamafile-harvester/harvest.py from HuggingFace; do not edit by hand.\n"
    "# Entries: {count}\n"
)


def read_registry(path):
    """Return (version, body) of an existing registry file, or (None, None)."""
    try:
        with open(path, encoding="utf-8") as f:
            text = f.read()
    except FileNotFoundError:
        return None, None
    m = re.search(r"^version:\s*\"?([0-9][^\"\s]*)\"?\s*$", text, re.M)
    if not m:
        return None, None
    return m.group(1), text[m.end():].lstrip("\n")


def bump_patch(version):
    major, minor, patch = (version.split("-")[0].split(".") + ["0", "0"])[:3]
    return f"{major}.{minor}.{int(patch) + 1}"


def read_by_base(path, quant_re):
    """The variants of an existing registry file, for --rename: the aliases
    are made again from the file names, with no network."""
    by_base = OrderedDict()
    with open(path, encoding="utf-8") as f:
        text = f.read()
    for block in re.split(r"^  - ", text, flags=re.M)[1:]:
        e = {k: json.loads(v) for k, v in re.findall(r"^\s*(\w+): (.+)$", block, re.M)}
        parsed = parse_filename(e["filename"], quant_re)
        if not parsed:
            continue
        base_alias, family_alias, quant, params_label, version = parsed
        merge_by_base(by_base, {base_alias: {quant: {
            "family_alias": family_alias, "quant": quant, "params": params_label, "version": version,
            "url": e["url"], "size_bytes": e["size_bytes"], "sha256": e.get("sha256", ""),
            "downloads": e["downloads"], "pipeline_tag": e.get("pipeline_tag", ""),
            "filename": e["filename"], "repo": e["repo"],
        }}})
    return by_base


def keep_known(fresh, known, is_there):
    """Add to fresh the files of the registry as it is now that the harvest did
    not find, so that a name in a project keeps its model: a search gives only
    the most downloaded repos, and one that drops out of it is still there.
    is_there(repo, filename) is asked once for each such file. Returns the
    names of the files that are kept."""
    kept = []
    for base_alias, variants in known.items():
        mine = fresh.get(base_alias, {})
        for quant, v in variants.items():
            if quant not in mine and is_there(v["repo"], v["filename"]):
                fresh.setdefault(base_alias, OrderedDict())[quant] = v
                kept.append(v["filename"])
    return kept


def file_is_there(api):
    """Whether HuggingFace still has a file, as keep_known asks it. Only a repo
    or a file that is gone for sure is False: a network error keeps the name."""
    files = {}

    def is_there(repo, filename):
        if repo not in files:
            try:
                files[repo] = {s.rfilename for s in api.model_info(repo).siblings or []}
            except Exception as ex:  # the hub raises a class for each HTTP status
                status = getattr(getattr(ex, "response", None), "status_code", None)
                files[repo] = set() if status in (401, 403, 404) else None
                print(f"  {repo}: {ex}", file=sys.stderr)
        return files[repo] is None or filename in files[repo]

    return is_there


def keep_registry(fresh, name, quant_re, api):
    """keep_known for the committed registry file name.yaml."""
    path = os.path.join(MODELS_DIR, name + ".yaml")
    if os.path.exists(path):
        kept = keep_known(fresh, read_by_base(path, quant_re), file_is_there(api))
        print(f"  {name}: kept {len(kept)} files that the search did not give", file=sys.stderr)
    return fresh


def registry_text(path, title, key, entries):
    """The registry file for entries: same version when the entries are
    unchanged, patch-bumped when they changed, 1.0.0 for a new file."""
    lines = [f"{key}:"]
    for e in entries:
        lines += yaml_entry_lines(e)
    body = "\n".join(lines).rstrip("\n") + "\n"
    old_version, old_body = read_registry(path)
    if old_version is None:
        version = "1.0.0"
    elif old_body == body:
        version = old_version
    else:
        version = bump_patch(old_version)
    return REGISTRY_HEADER.format(title=title, count=len(entries)) + f"version: {version}\n" + body


def main():
    parser = argparse.ArgumentParser(description="Harvest llamafile models from HuggingFace")
    parser.add_argument("--write", action="store_true", help="Write to source tree")
    parser.add_argument("--output", default=None, help="Output directory for generated files")
    parser.add_argument("--limit", type=int, default=40, help="Max top models to include")
    parser.add_argument("--include-others", action="store_true",
                        help="Include non-mozilla-ai models")
    parser.add_argument("--gguf", action="store_true",
                        help="Also harvest GGUF models from HuggingFace")
    parser.add_argument(
        "--chinese-labs",
        action=argparse.BooleanOptionalAction,
        default=None,
        help="Include Chinese AI labs (DeepSeek, Qwen, Yi, GLM, InternLM, …) in GGUF harvest. "
             "Default: on when --gguf is set. Use --no-chinese-labs to disable.",
    )
    parser.add_argument("--rename", action="store_true",
                        help="Make the aliases of the existing files again, with no network")
    args = parser.parse_args()
    # Nightly and local GGUF harvests must keep Chinese labs unless explicitly disabled.
    if args.chinese_labs is None:
        args.chinese_labs = bool(args.gguf)

    if args.output:
        out_dir = args.output
    elif args.write:
        out_dir = MODELS_DIR
    else:
        out_dir = None

    if args.rename:
        write_registries(out_dir, _build_entries(read_by_base(os.path.join(MODELS_DIR, "llamafile.yaml"), QUANT_RE)),
                         _build_entries(read_by_base(os.path.join(MODELS_DIR, "gguf.yaml"), GGUF_QUANT_RE)))
        return

    api = new_hf_api()
    all_models = list(api.list_models(search="llamafile", sort="downloads", limit=200))
    all_models.sort(key=lambda m: m.downloads or 0, reverse=True)

    primary = [m for m in all_models if m.modelId.startswith("mozilla-ai/")]
    secondary = (
        [m for m in all_models if not m.modelId.startswith("mozilla-ai/") and m.modelId.startswith("jartine/")]
        if args.include_others
        else []
    )

    candidates = primary + secondary

    entries = _build_entries(keep_registry(
        _harvest_by_extension(candidates, api, args, ".llamafile", QUANT_RE, parse_llamafile_name),
        "llamafile", QUANT_RE, api))

    # ── GGUF harvesting ──
    ggufs = OrderedDict()  # all searches together, so that an alias is there once
    if args.gguf:
        gguf_models = list(api.list_models(search="gguf", sort="downloads", limit=200))
        gguf_models.sort(key=lambda m: m.downloads or 0, reverse=True)
        gguf_primary = [m for m in gguf_models]
        ggufs = _harvest_by_extension(gguf_primary, api, args, ".gguf", GGUF_QUANT_RE, parse_gguf_name)

        # ── llmfit gguf_sources seed ──
        # Top-download HF search currently surfaces brand-new models that
        # llmfit does not know. Seed the catalog with every GGUF repo llmfit
        # already scores so the model picker can show fit levels.
        llmfit_repos = load_llmfit_gguf_repos()
        if llmfit_repos:
            print(f"  llmfit: {len(llmfit_repos)} gguf_sources repos", file=sys.stderr)
            # limit=0: process every llmfit-sourced repo, not just top N.
            merge_by_base(ggufs, _harvest_by_extension(
                [_SeedModel(r) for r in llmfit_repos], api, args, ".gguf", GGUF_QUANT_RE, parse_gguf_name, limit=0,
            ))
        else:
            print("  llmfit: not available — skip gguf_sources seed", file=sys.stderr)

        # ── Chinese AI labs GGUF harvest ──
        # Required for DeepSeek/Qwen/Yi/GLM/… coverage. Default on with --gguf.
        if not args.chinese_labs:
            print("  chinese-labs: skipped (--no-chinese-labs)", file=sys.stderr)
        if args.chinese_labs:
            for name_filter, query in CHINESE_AI_LABS:
                try:
                    lab_models = list(api.list_models(search=query, sort="downloads", limit=50))
                    lab_models.sort(key=lambda m: m.downloads or 0, reverse=True)
                    lab_filtered = [m for m in lab_models if name_filter in m.modelId.lower()]
                    print(f"  {name_filter}: {len(lab_models)} search results, {len(lab_filtered)} after name filter")
                    if lab_filtered:
                        merge_by_base(ggufs, _harvest_by_extension(
                            lab_filtered, api, args, ".gguf", GGUF_QUANT_RE, parse_gguf_name))
                except Exception as ex:
                    print(f"  {name_filter}: FAILED — {ex}")

        keep_registry(ggufs, "gguf", GGUF_QUANT_RE, api)

    write_registries(out_dir, entries, _build_entries(ggufs))


def write_registries(out_dir, entries, gguf_entries):
    """Write both registry files, or print them when out_dir is None."""
    llamafile_path = os.path.join(out_dir or MODELS_DIR, "llamafile.yaml")
    gguf_path = os.path.join(out_dir or MODELS_DIR, "gguf.yaml")
    llamafile_text = registry_text(llamafile_path, "llamafile", "llamafiles", entries)
    gguf_text = registry_text(gguf_path, "GGUF", "ggufs", gguf_entries) if gguf_entries else ""

    if not out_dir:
        print(llamafile_text)
        if gguf_text:
            print(gguf_text)
        return

    os.makedirs(out_dir, exist_ok=True)
    with open(llamafile_path, "w", encoding="utf-8") as f:
        f.write(llamafile_text)
    print(f"Wrote {len(entries)} entries to {llamafile_path}", file=sys.stderr)
    if gguf_text:
        with open(gguf_path, "w", encoding="utf-8") as f:
            f.write(gguf_text)
        print(f"Wrote {len(gguf_entries)} GGUF entries to {gguf_path}", file=sys.stderr)


if __name__ == "__main__":
    main()
