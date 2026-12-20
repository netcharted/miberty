#!/bin/sh
# Optional operator action. Nothing is downloaded during builds or startup.
set -eu
cd "$(dirname "$0")/.."
dest=mibs/axis
mkdir -p "$dest"
tmp=$(mktemp -d "$dest/.fetch.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
for tool in snmptranslate shasum; do command -v "$tool" >/dev/null || { echo "Missing $tool" >&2; exit 1; }; done
for name in AXIS-ROOT-MIB AXIS-VIDEO-MIB; do
    if [ -n "${1:-}" ]; then
        cp "$1/$name.txt" "$tmp/$name.txt"
    else
        curl -fsSL --proto '=https' --proto-redir '=https' --max-time 30 \
            "https://raw.githubusercontent.com/librenms/librenms/master/mibs/axis/$name" -o "$tmp/$name.txt"
    fi
done
(
    cd "$tmp"
    shasum -a 256 -c <<'HASHES'
ae098c4216b42a4d4187bacef6b34b48d93c9271507735c10d1a2305602efb61  AXIS-ROOT-MIB.txt
aec09bc662a65faf97b83ef915065359f615ebef02747ac3874d0c328f4b85c6  AXIS-VIDEO-MIB.txt
HASHES
    resolve() { snmptranslate -M "+$PWD" -m AXIS-VIDEO-MIB -On "AXIS-VIDEO-MIB::$1"; }
    test "$(resolve tempSensorStatus)" = .1.3.6.1.4.1.368.4.1.3.1.3
    test "$(resolve tempSensorValue)" = .1.3.6.1.4.1.368.4.1.3.1.4
)
mv "$tmp"/*.txt "$dest/"
echo "Verified both AXIS columns in $dest"
