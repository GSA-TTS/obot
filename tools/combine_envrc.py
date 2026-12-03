"""Combine allowlisted provider metadata without executing image-supplied shell."""

import re
import sys
from pathlib import Path


def combine(root):
    values = {"OBOT_SERVER_PROVIDER_REGISTRIES": [], "OBOT_SERVER_VERSIONS": []}
    files = sorted(root.glob(".envrc.*"))
    if not files:
        raise ValueError("Missing provider environment metadata")
    for file in files:
        if file.is_symlink() or not file.is_file():
            raise ValueError("Invalid provider metadata file")
        seen = set()
        for line in file.read_text().splitlines():
            if not line.strip() or line.lstrip().startswith("#"):
                continue
            match = re.fullmatch(r'export (OBOT_SERVER_PROVIDER_REGISTRIES|OBOT_SERVER_VERSIONS)="([A-Za-z0-9_./,@=:+-]*)"', line)
            if not match or match[1] in seen:
                raise ValueError("Unsupported or duplicate provider metadata assignment")
            key, value = match.groups()
            seen.add(key)
            # Existing encryption metadata ends its version list with a comma.
            for item in value.rstrip(",").split(",") if value else []:
                if key == "OBOT_SERVER_PROVIDER_REGISTRIES":
                    if not item.startswith("/obot-providers/") or ".." in item.split("/"):
                        raise ValueError("Invalid provider registry path")
                elif not re.fullmatch(r"[A-Za-z0-9_./-]+=[A-Za-z0-9_.+-]+", item):
                    raise ValueError("Invalid provider version metadata")
                if item not in values[key]:
                    values[key].append(item)
    output = root / ".envrc.providers"
    if output.is_symlink():
        raise ValueError("Symlinked combined provider metadata")
    output.write_text("".join(f'export {key}="{",".join(items)}"\n' for key, items in values.items()))


if __name__ == "__main__":
    if len(sys.argv) > 2:
        raise SystemExit("usage: combine_envrc.py [provider-root]")
    try:
        combine(Path(sys.argv[1]) if len(sys.argv) == 2 else Path("/obot-providers"))
    except (OSError, ValueError) as error:
        raise SystemExit(f"Provider metadata combination failed: {error}") from error
