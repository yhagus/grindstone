"""Check one go test -json stream against two independently retained manifests."""
import json
import sys


def identity(path):
    with open(path, encoding="utf-8") as manifest:
        image = json.load(manifest)
    return (f"candidate {image['version']} revision {image['revision']} "
            f"backend {image['backend']['digest']} web {image['web']['digest']}")


def verify(target, source, report):
    if target == source:
        sys.exit("source and destination must differ")
    stages = {
        "TestDeployment": [target],
        "TestDeploymentOrigins": [target],
        "TestProductJourney": [target],
        "TestReleaseIsolation": [target],
        "TestReleaseUpgrade": [source, target],
    }
    seen = {}
    passed = set()
    complete = False
    for line in report:
        event = json.loads(line)
        if complete or event["Package"] != "grindstone/tests/deployment":
            sys.exit("expected one deployment suite")
        action = event["Action"]
        if action in ("skip", "fail"):
            sys.exit("failed or skipped check")
        name = event.get("Test")
        if not name and action == "pass":
            complete = True
        if name not in stages:
            continue
        if action == "run":
            if name in seen:
                sys.exit(f"duplicate run of {name}")
            seen[name] = []
        if action == "output":
            message = event["Output"].strip().split(": ", 1)[-1]
            if message.startswith("candidate "):
                seen[name].append(message)
        if action == "pass":
            if seen.get(name) != stages[name]:
                sys.exit(f"missing or mismatched images in {name}")
            passed.add(name)
    if not complete or passed != stages.keys():
        sys.exit("incomplete deployment evidence")
    print(target)
    print("Packaged rehearsals passed. Review CI and residual risks separately.")


if __name__ == "__main__":
    _, destination, baseline, events = sys.argv
    with open(events, encoding="utf-8") as stream:
        verify(identity(destination), identity(baseline), stream)
