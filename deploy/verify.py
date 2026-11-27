"""Compare deployed controller targets with one frozen Apollo release snapshot."""
import argparse
import json
import subprocess
import sys
import time


def cm_data(ns, name):
    cmd = ["kubectl", "--request-timeout=10s", "-n", ns, "get", "configmap", name, "-o", "json"]
    return json.loads(subprocess.check_output(cmd, timeout=15)).get("data", {})


def differences(expected, actual, keys):
    if not keys:
        raise ValueError("target has no managed keys")
    for key in keys:
        if not isinstance(expected.get(key), str):
            raise ValueError("invalid or missing Apollo key: " + key)
    return [key for key in keys if expected[key] != actual.get(key)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("release", help="saved /configs response")
    parser.add_argument("--settings-namespace", default="apollo-sync")
    parser.add_argument("--settings-name", default="apollo-client-settings")
    parser.add_argument("--wait", type=int, default=0, help="seconds to retry drift (default: check once)")
    args = parser.parse_args()
    if args.wait < 0:
        parser.error("--wait must be non-negative")
    with open(args.release, encoding="utf-8") as f:
        release = json.load(f)
    settings = json.loads(cm_data(args.settings_namespace, args.settings_name)["client.json"])
    targets = settings["targets"]
    if not targets or not release.get("releaseKey"):
        raise ValueError("empty targets or missing releaseKey")
    deadline = time.monotonic() + args.wait
    while True:
        drift = False
        for t in targets:
            ns, name = t["namespace"], t["configMap"]
            keys = differences(release["configurations"], cm_data(ns, name), t["keys"])
            print(release["releaseKey"], ns, name, "DRIFT " + ",".join(keys) if keys else "MATCH", flush=True)
            drift |= bool(keys)
        remaining = deadline - time.monotonic()
        if not drift or remaining <= 0:
            return int(drift)
        time.sleep(min(2, remaining))


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (KeyError, ValueError, TypeError, OSError, subprocess.SubprocessError) as exc:
        print("ERROR:", exc, file=sys.stderr)
        sys.exit(2)
