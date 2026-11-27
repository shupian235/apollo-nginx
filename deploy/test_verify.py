import unittest
from verify import differences

class VerificationTests(unittest.TestCase):
    def test_only_managed_keys(self):
        self.assertEqual(differences({"k": ""}, {"k": "", "other": "ok"}, ["k"]), [])
    def test_absent_target_is_not_empty(self):
        self.assertEqual(differences({"k": ""}, {}, ["k"]), ["k"])
    def test_missing_source_is_error(self):
        with self.assertRaises(ValueError):
            differences({}, {}, ["k"])
    def test_exact_multiline(self):
        self.assertEqual(differences({"k": "a\n"}, {"k": "a"}, ["k"]), ["k"])
