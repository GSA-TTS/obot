"""Verify an extracted final-image provider tree without executing providers."""

import os
import sys
from pathlib import Path

from combine_envrc import combine


def verify(root):
    if root.is_symlink() or not root.is_dir():
        raise ValueError("Missing or symlinked provider tree")
    files = {
        "login.gov-auth-provider/bin/obot-provider",
        "auth-providers/login.gov-auth-provider.yaml",
        "auth-providers-common/templates/error.html",
    }
    dirs = {p.as_posix() for f in files for p in Path(f).parents if p != Path('.')}
    registry = root / "providers"
    for path in root.rglob('*'):
        if path.is_symlink():
            raise ValueError("Unexpected provider tree symlink")
        relative = path.relative_to(root).as_posix()
        if relative.startswith("providers/"):
            name = path.relative_to(registry).as_posix()
            if name not in (dirs if path.is_dir() else files):
                raise ValueError("Unexpected auth/model provider content")
        elif relative != "providers" and not (path.is_file() and path.parent == root and path.name.startswith('.envrc.')):
            raise ValueError("Unexpected additional provider registry")
    for name in files:
        path = registry / name
        if not path.is_file() or not path.stat().st_size:
            raise ValueError("Missing or empty required Login.gov file")
    if not os.access(registry / "login.gov-auth-provider/bin/obot-provider", os.X_OK):
        raise ValueError("Login.gov binary is not executable")
    manifest = (registry / "auth-providers/login.gov-auth-provider.yaml").read_text().splitlines()
    if "command: login.gov-auth-provider/bin/obot-provider" not in manifest or "postgresTablePrefix: logingov_" not in manifest:
        raise ValueError("Incorrect Login.gov manifest contract")
    if any("OBOT_AUTH_PROVIDER_TOKEN_REFRESH_DURATION" in line for line in manifest):
        raise ValueError("Unsupported refresh option")
    # Validate metadata using the same parser without modifying the extracted tree.
    import tempfile
    import shutil
    with tempfile.TemporaryDirectory() as directory:
        copy = Path(directory)
        for path in root.glob('.envrc.*'):
            shutil.copyfile(path, copy / path.name)
        combine(copy)
        combined = (copy / '.envrc.providers').read_text()
    expected = 'export OBOT_SERVER_PROVIDER_REGISTRIES="/obot-providers/providers"'
    if expected not in combined.splitlines() or (root / '.envrc.providers').read_text() != combined:
        raise ValueError("Incorrect or inconsistent combined provider metadata")
    print("PASS: final gateway image contains only Login.gov auth, no model/enterprise providers")


if __name__ == '__main__':
    try:
        verify(Path(sys.argv[1]))
    except (IndexError, OSError, ValueError) as error:
        raise SystemExit(f"Gateway provider verification failed: {error}") from error
