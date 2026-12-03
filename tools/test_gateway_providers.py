import tempfile
import unittest
from pathlib import Path

from combine_envrc import combine
from verify_gateway_providers import verify


class GatewayTests(unittest.TestCase):
    def test_isolated_layout_and_reject_other_providers(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            files = {
                '.envrc.providers.logingov': 'export OBOT_SERVER_PROVIDER_REGISTRIES="/obot-providers/providers"\n',
                'providers/login.gov-auth-provider/bin/obot-provider': 'not executed',
                'providers/auth-providers/login.gov-auth-provider.yaml': 'command: login.gov-auth-provider/bin/obot-provider\npostgresTablePrefix: logingov_\n',
                'providers/auth-providers-common/templates/error.html': 'template',
            }
            for name, text in files.items():
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(text)
            (root / 'providers/login.gov-auth-provider/bin/obot-provider').chmod(0o755)
            combine(root)
            verify(root)
            for name in ('providers/model-providers', 'enterprise-providers', 'gsa-tools'):
                extra = root / name
                extra.mkdir()
                with self.assertRaises(ValueError):
                    verify(root)
                extra.rmdir()
            (root / '.envrc.providers').write_text('export OBOT_SERVER_PROVIDER_REGISTRIES="/obot-providers/enterprise"\n')
            with self.assertRaises(ValueError):
                verify(root)


if __name__ == '__main__':
    unittest.main()
