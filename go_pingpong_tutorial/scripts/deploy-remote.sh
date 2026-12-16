set -eu
tmp=$(mktemp /tmp/pingpong.XXXXXXXX)
trap 'rm -f "$tmp"' EXIT
aws s3 cp '__S3_URI__' "$tmp" --region '__REGION__'
printf '%s  %s\n' '__SHA256__' "$tmp" | sha256sum -c -
systemctl stop pingpong.service
install -m 755 "$tmp" /usr/local/bin/pingpong
systemctl enable --now pingpong.service
systemctl is-active --quiet pingpong.service
curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 5 http://127.0.0.1:8080/ping
