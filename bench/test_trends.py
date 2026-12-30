import unittest

from trends import compare, markdown


def report(rev, size, **settings):
    sample = {"seconds": 0.2, "peak_bytes": 1 << 20}
    result = dict(machine="x86_64", system="Linux", go="go1.27.5", revision=rev,
                  cli_bytes=size, binary_bytes=size, empty_gem_cache=sample,
                  warm_gem_cache=[sample, sample, dict(sample, seconds=1)],
                  standalone=[sample], build=sample,
                  link=["array-128 100 iterations 150.23 us/call"])
    return {**result, **settings}


class TestTrends(unittest.TestCase):
    def test_baseline(self):
        previous = [report("a", 1), report("b", 1, machine="arm64"),
                    report("c", 1, system="Darwin"), report("d", 1, go="other"),
                    report("e", 100), report("e", 900), report("f", 101),
                    report("g", 99), report("h", 100), report("i", 104), report("j", 1)]
        data = compare(report("a", 130), previous)
        self.assertEqual(list(data["history"]), list("efghi"))
        rows = data["metrics"]
        self.assertEqual(rows["cli_bytes"]["median"], 100)
        self.assertTrue(rows["cli_bytes"]["review"])
        self.assertEqual(rows["warm_gem_cache.seconds"]["value"], 0.2)
        self.assertIn("1.00 MiB", "\n".join(markdown(data)))

    def test_sparse_and_noisy(self):
        previous = [report("a", 50), report("b", 100), report("c", 150)]
        now = report("d", 130, link=["array-128 100 iterations 250.23 us/call 23.03 Ruby objects/call"])
        rows = compare(now, previous)["metrics"]
        self.assertFalse(rows["cli_bytes"]["review"])
        self.assertTrue(rows["link.array-128.us"]["review"])
        self.assertEqual(rows["link.array-128.objects"], {"samples": 0, "value": 23.03})
        self.assertNotIn("review", compare(now, previous[:2])["metrics"]["cli_bytes"])
        self.assertIn("No matches", "\n".join(markdown(compare(now, []))))


if __name__ == "__main__":
    unittest.main()
