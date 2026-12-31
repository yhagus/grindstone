# Sourced after selecting the version and revision for either release build.
backend=grindstone:$version-$revision
web=grindstone-web:$version-$revision
for image in "$backend" "$web"; do
    if docker image inspect "$image" >/dev/null 2>&1; then
        echo "tag already exists: $image" >&2
        exit 1
    fi
done
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git archive "$revision" > "$tmp/source.tar"
mkdir "$tmp/source"
tar -xf "$tmp/source.tar" -C "$tmp/source"
