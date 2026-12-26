import unittest

from scripts.check_sandbox import validate_environment


class SandboxPreflightTests(unittest.TestCase):
    def test_safe_defaults(self):
        validate_environment({})

    def test_explicit_safe_configuration(self):
        validate_environment({
            "QBIT_MODE": "sandbox",
            "QBIT_REAL_MONEY_ENABLED": "false",
        })

    def test_non_sandbox_modes_rejected(self):
        for mode in ("production", "live", "", "unknown"):
            with self.subTest(mode=mode), self.assertRaises(ValueError):
                validate_environment({"QBIT_MODE": mode})

    def test_real_money_flag_rejected_unless_explicitly_false(self):
        for value in ("true", "1", "yes", "on", "", "unknown"):
            with self.subTest(value=value), self.assertRaises(ValueError):
                validate_environment({"QBIT_REAL_MONEY_ENABLED": value})


if __name__ == "__main__":
    unittest.main()
