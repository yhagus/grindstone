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
    for shape, checks in {
        "local_dependencies": [
            "setup,_seed_and_new_containers_keep_the_account_and_the_session",
            "a_stopped_queue_differs_from_an_idle_one",
            "a_queue_that_hangs_is_unhealthy",
            "recovers_from_a_stopped_postgres",
            "recovers_from_a_stopped_redis",
            "down_keeps_the_data",
        ],
        "external_dependencies": [
            "a_stopped_worker_hands_its_delivery_to_the_next_one",
            "recovers_from_an_unreachable_postgres",
            "recovers_from_an_unreachable_redis",
            "the_images_hold_no_fixture",
        ],
    }.items():
        parent = f"TestDeployment/{shape}"
        stages[parent] = []
        for check in checks:
            stages[f"{parent}/{check}"] = []
    for shape in ("local", "external"):
        stages[f"TestDeploymentOrigins/{shape}"] = []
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
            if name in passed or seen.get(name) != stages[name]:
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
