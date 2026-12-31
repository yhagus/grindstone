"""Check both local images, including files superseded in a later layer."""
import json
import re
import subprocess
import sys
import tarfile
import tempfile
from pathlib import PurePosixPath

SECRET = re.compile(
    rb"-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----"
    rb"|(?:JWT_SECRET|OUTBOX_ENCRYPTION_KEY|BACKUP_ENCRYPTION_KEY|DB_PASSWORD|"
    rb"SEED_ADMIN_PASSWORD|STORAGE_ACCESS_KEY|STORAGE_SECRET_KEY|SMTP_PASSWORD|REDIS_PASSWORD|"
    rb"VAPID_PRIVATE_KEY)=[^\s\"'\\]+"
)


def check(stream):
    tail = b""
    while chunk := stream.read(1024 * 1024):
        block = tail + chunk
        if SECRET.search(block):
            sys.exit("candidate rejected: possible embedded secret")
        tail = block[-128:]


def scan(archive):
    with tarfile.open(fileobj=archive) as saved:
        image, = json.load(saved.extractfile("manifest.json"))
        check(saved.extractfile(image["Config"]))
        if not image["Layers"]:
            sys.exit("candidate rejected: no image layers")
        for name in image["Layers"]:
            with tarfile.open(fileobj=saved.extractfile(name), mode="r|*") as layer:
                for entry in layer:
                    if PurePosixPath(entry.name).name.startswith(".env"):
                        sys.exit("candidate rejected: environment file")
                    if entry.isfile():
                        check(layer.extractfile(entry))


def inspect(tag, version, revision):
    info, = json.loads(subprocess.check_output(["docker", "image", "inspect", tag]))
    labels = info["Config"]["Labels"]
    if (labels.get("org.opencontainers.image.revision") != revision or
            labels.get("org.opencontainers.image.version") != version):
        sys.exit("candidate rejected: image labels differ")
    with tempfile.TemporaryFile() as archive:
        subprocess.run(["docker", "image", "save", info["Id"]], stdout=archive, check=True)
        archive.seek(0)
        scan(archive)
    print(tag, info["Id"], "labels and layer checks passed")
    return {"tag": tag, "digest": info["Id"]}


if __name__ == "__main__":
    _, version, revision, backend, web, manifest = sys.argv
    result = {"revision": revision, "version": version,
              "backend": inspect(backend, version, revision),
              "web": inspect(web, version, revision)}
    with open(manifest, "x", encoding="utf-8") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
