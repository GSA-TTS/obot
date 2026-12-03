"""Derive a truthful fork version from an ancestral stable release tag."""

import re
import subprocess


def derive(description):
    match = re.fullmatch(r"(v[0-9]+\.[0-9]+\.[0-9]+)-([0-9]+)-g([a-f0-9]+)", description)
    if not match:
        raise ValueError("Missing stable release ancestry or invalid git description")
    tag, distance, revision = match.groups()
    return tag if distance == "0" else f"{tag}+gsa.{distance}.g{revision}"


if __name__ == "__main__":
    try:
        description = subprocess.check_output(
            ["git", "describe", "--tags", "--match", "v[0-9]*", "--exclude", "*-*", "--long", "--abbrev=12"],
            text=True,
        ).strip()
        print(derive(description))
    except (subprocess.CalledProcessError, ValueError) as error:
        raise SystemExit(f"Build version derivation failed: {error}") from error
