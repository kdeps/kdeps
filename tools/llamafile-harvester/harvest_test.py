#!/usr/bin/env python3
"""Tests for the llamafile and GGUF harvest: names, best file, sha256."""

import io
import os
import sys
import unittest
from contextlib import redirect_stderr
from types import SimpleNamespace

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import harvest  # noqa: E402

SHA = "ab" * 32


def variant(sha=""):
    return {
        "family_alias": "tiny", "quant": "Q4_K_M", "params": "1B", "version": "1",
        "url": "https://huggingface.co/o/r/resolve/main/tiny.Q4_K_M.gguf",
        "size_bytes": 10, "sha256": sha, "downloads": 1, "pipeline_tag": "",
        "filename": "tiny.Q4_K_M.gguf", "repo": "o/r",
    }


class LfsSha256Test(unittest.TestCase):
    def test_object_and_dict(self):
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace(lfs=SimpleNamespace(sha256=SHA))), SHA)
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace(lfs={"sha256": SHA.upper()})), SHA)

    def test_no_or_bad_hash(self):
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace(lfs=None)), "")
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace()), "")
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace(lfs={"sha256": "abc"})), "")
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace(lfs={"sha256": "zz" * 32})), "")
        self.assertEqual(harvest.lfs_sha256(SimpleNamespace(lfs=SimpleNamespace(sha256=None))), "")


class EntryLinesTest(unittest.TestCase):
    def test_sha256_line_after_size(self):
        lines = harvest.yaml_entry_lines(harvest.make_entry("tiny", variant(SHA)))
        i = lines.index("    size_bytes: 10")
        self.assertEqual(lines[i + 1], f'    sha256: "{SHA}"')

    def test_no_sha256_line_without_hash(self):
        lines = harvest.yaml_entry_lines(harvest.make_entry("tiny", variant()))
        self.assertFalse(any("sha256" in line for line in lines))


class AliasTest(unittest.TestCase):
    """Which file an alias names."""

    def entries(self, *files):
        """The {alias: filename} of (repo, filename, downloads) files."""
        by_base = harvest.OrderedDict()
        for repo, filename, downloads in files:
            parsed = harvest.parse_gguf_name(filename)
            if not parsed:
                continue
            base, family, quant, params, version = parsed
            v = variant()
            v.update(family_alias=family, quant=quant, params=params, version=version,
                     repo=repo, filename=filename, downloads=downloads)
            harvest.merge_by_base(by_base, {base: {quant: v}})
        built = harvest._build_entries(by_base)
        self.assertEqual(len(built), len({e["alias"] for e in built}), "an alias is there twice")
        return {e["alias"]: e["filename"] for e in built}

    def test_letters_after_the_version_are_another_family(self):
        got = self.entries(
            ("o/guard", "Qwen3Guard-Gen-4B-Q4_K_M.gguf", 900),
            ("o/vl", "Qwen3VL-8B-Instruct-Q4_K_M.gguf", 900),
            ("o/q", "Qwen3-4B-Instruct-Q4_K_M.gguf", 1))
        self.assertEqual(got["qwen3"], "Qwen3-4B-Instruct-Q4_K_M.gguf")
        self.assertEqual(got["qwen3:4b"], "Qwen3-4B-Instruct-Q4_K_M.gguf")
        self.assertIn("qwen3guard:4b", got)
        self.assertIn("qwen3vl", got)

    def test_family_is_the_smallest_model_of_all_repos(self):
        got = self.entries(("o/a", "Qwen3.5-9B-Q4_K_M.gguf", 9), ("o/b", "Qwen3.5-4B-Q4_K_M.gguf", 1))
        self.assertEqual(got["qwen3.5"], "Qwen3.5-4B-Q4_K_M.gguf")

    def test_original_before_derivative(self):
        got = self.entries(
            ("o/a", "Qwen3.5-9B-Kimi-k3-Distilled.Q4_K_M.gguf", 900),
            ("o/b", "Qwen3.5-9B-Q4_K_M.gguf", 1),
            ("o/c", "Qwen3.5-2b-Kimi-and-Opus-Distillation.Q4_K_M.gguf", 900))
        self.assertEqual(got["qwen3.5:9b"], "Qwen3.5-9B-Q4_K_M.gguf")
        self.assertEqual(got["qwen3.5"], "Qwen3.5-9B-Q4_K_M.gguf")
        self.assertIn("qwen3.5:2b", got, "a derivative with no original keeps its name")

    def test_folders_and_draft_models(self):
        got = self.entries(
            ("o/a", "recompute-20261205/gguf/Qwen4-35B-A3B-Q4_K_M.gguf", 900),
            ("o/b", "Qwen4-35B-A3B-Q4_K_M.gguf", 1),
            ("o/b", "dflash2/Qwen4-35B-A3B-Dflash2-Q8_0.gguf", 900))
        self.assertEqual(got, {a: "Qwen4-35B-A3B-Q4_K_M.gguf" for a in ("qwen4", "qwen4:35b", "qwen4:35b-q4")})

    def test_committed_files_follow_the_rules(self):
        for name, quant_re in (("gguf", harvest.GGUF_QUANT_RE), ("llamafile", harvest.QUANT_RE)):
            path = os.path.join(harvest.MODELS_DIR, name + ".yaml")
            with open(path, encoding="utf-8") as f:
                aliases = harvest.re.findall(r'^  - alias: "(.+)"$', f.read(), harvest.re.M)
            want = [e["alias"] for e in harvest._build_entries(harvest.read_by_base(path, quant_re))]
            self.assertCountEqual(aliases, want, name)


class KeepKnownTest(unittest.TestCase):
    """A name that projects use stays when the search does not give its file."""

    def setUp(self):
        self.fresh = self.by_base("GLM-4.7-REAP-218B-A32B.Q4_K_M.gguf")
        self.known = self.by_base("GLM-4.7-Flash-REAP-23B-A3B-Q4_K_M.gguf", "GLM-4.7-REAP-218B-old-A32B.Q4_K_M.gguf")

    @staticmethod
    def by_base(*filenames):
        by_base = harvest.OrderedDict()
        for filename in filenames:
            base, family, quant, params, version = harvest.parse_gguf_name(filename)
            v = variant()
            v.update(family_alias=family, quant=quant, params=params, version=version, filename=filename)
            harvest.merge_by_base(by_base, {base: {quant: v}})
        return by_base

    def names(self):
        return {e["alias"]: e["filename"] for e in harvest._build_entries(self.fresh)}

    def test_a_name_stays(self):
        kept = harvest.keep_known(self.fresh, self.known, lambda repo, filename: True)
        self.assertEqual(kept, ["GLM-4.7-Flash-REAP-23B-A3B-Q4_K_M.gguf"])
        got = self.names()
        self.assertEqual(got["glm4.7:23b"], "GLM-4.7-Flash-REAP-23B-A3B-Q4_K_M.gguf")
        self.assertEqual(got["glm4.7"], got["glm4.7:23b"], "the short name is the smallest model, as before")
        self.assertEqual(got["glm4.7:218b"], "GLM-4.7-REAP-218B-A32B.Q4_K_M.gguf", "the harvest wins")

    def test_a_file_that_is_gone_goes(self):
        self.assertEqual(harvest.keep_known(self.fresh, self.known, lambda repo, filename: False), [])
        self.assertNotIn("glm4.7:23b", self.names())

    def test_file_is_there(self):
        calls = []

        def model_info(repo):
            calls.append(repo)
            if repo == "o/here":
                return SimpleNamespace(siblings=[SimpleNamespace(rfilename="a.gguf")])
            error = OSError(repo)
            if repo == "o/gone":
                error.response = SimpleNamespace(status_code=404)
            raise error

        with redirect_stderr(io.StringIO()):
            is_there = harvest.file_is_there(SimpleNamespace(model_info=model_info))
            self.assertTrue(is_there("o/here", "a.gguf"))
            self.assertFalse(is_there("o/here", "b.gguf"))
            self.assertFalse(is_there("o/gone", "a.gguf"))
            self.assertTrue(is_there("o/no-network", "a.gguf"))
        self.assertEqual(calls, ["o/here", "o/gone", "o/no-network"], "each repo is asked once")


class NewHfApiTest(unittest.TestCase):
    def test_exits_without_huggingface_hub(self):
        saved = harvest.HfApi
        harvest.HfApi = None
        try:
            err = io.StringIO()
            with redirect_stderr(err), self.assertRaises(SystemExit) as cm:
                harvest.new_hf_api()
            self.assertEqual(cm.exception.code, 1)
            self.assertIn("huggingface_hub is not installed", err.getvalue())
        finally:
            harvest.HfApi = saved


if __name__ == "__main__":
    unittest.main()
