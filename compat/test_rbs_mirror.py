import hashlib
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import rbs_mirror


class MirrorTest(unittest.TestCase):
    @patch.dict(os.environ, {"GRUBY_OFFLINE": "1"})
    def test_offline_guest_objects(self):
        with tempfile.TemporaryDirectory() as tmp:
            cache = Path(tmp)
            root = cache / "root"
            with self.assertRaisesRegex(ValueError, "offline cache miss"):
                rbs_mirror.stage(root, cache)
            repo = cache / "source"
            subprocess.run(["git", "init", "--bare", "-q", "--template=",
                            "--object-format=sha1", repo], check=True)

            def git(*args, data=b""):
                return subprocess.check_output(["git", "-C", repo, *args], input=data).strip()

            tree = git("mktree")
            identity = b"Guest <guest@example.org> 1700000000 +0000"
            commit = git("hash-object", "-w", "-t", "commit", "--stdin",
                         data=b"tree %s\nauthor %s\ncommitter %s\n\ntest\n" % (tree, identity, identity))
            git("hash-object", "-w", "--stdin", data=b"private")
            repo.rename(cache / ("collection-" + hashlib.sha256(commit).hexdigest()))
            with patch.object(rbs_mirror, "REVISIONS", (commit.decode(),)):
                rbs_mirror.stage(root, cache)
            repo = root / "git-mirrors" / hashlib.sha256(rbs_mirror.URL.encode()).hexdigest()
            self.assertEqual(git("rev-parse", "HEAD"), commit)
            self.assertEqual(git("rev-parse", "HEAD^{tree}"), tree)
            self.assertEqual(len(list((repo / "objects").glob("??/*"))), 2)
