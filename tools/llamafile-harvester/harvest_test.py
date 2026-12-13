#!/usr/bin/env python3
"""sha256 tests for the llamafile and GGUF harvest."""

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
