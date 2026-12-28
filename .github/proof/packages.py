"""Makes nfpm's settings for the Linux package from .goreleaser.yml."""
import json
import sys

import yaml

version, binary = sys.argv[1:]
with open(".goreleaser.yml", encoding="utf-8") as file:
    package = yaml.safe_load(file)["nfpms"][0]
for key in ("id", "ids", "formats", "file_name_template", "bindir"):
    package.pop(key, None)
package["depends"] = package.pop("dependencies")
package["name"] = package.pop("package_name")
package.update(arch="amd64", platform="linux", version=version, version_schema="none")
package["contents"].append({"src": binary, "dst": "/usr/bin/trellisd", "file_info": {"mode": 0o755}})
for entry in package["contents"]:
    info = entry.get("file_info", {})
    if isinstance(info.get("mode"), str):
        info["mode"] = int(info["mode"], 0)
json.dump(package, sys.stdout, indent=1)
