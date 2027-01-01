#!/usr/bin/env bash
# Temporary: the file server steps against an S3 server (moto).
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../../.." && pwd)
. "$here/lib.sh"; . "$here/files.sh"
work=$(mktemp -d); cd "$work"
export HOME="$work/home"; mkdir -p "$HOME"
(cd "$repo" && go build -o "$work/bin/kdeps" .); export PATH="$work/bin:$PATH"
pip install -q 'moto[server]' 2>&1 | tail -1
moto_server -p 9000 > moto.log 2>&1 &
sleep 5
AWS_ACCESS_KEY_ID=ann AWS_SECRET_ACCESS_KEY=secret AWS_DEFAULT_REGION=us-east-1 aws --endpoint-url http://localhost:9000 s3 mb s3://my-bucket
fs() { say "file server: $1"; local d="fs-$1"; files_case "$d"; printf '%s\n' "${@:2}" > "$d/.env"; run1 "$d"; ls "$d/inbox" 2>&1; }
fs s3 'FILE_SERVER_URL=s3://my-bucket?endpoint=http://localhost:9000' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret'
fs s3-region 'FILE_SERVER_URL=s3://my-bucket?endpoint=http://localhost:9000&region=us-east-1' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret'
say "what the bucket has at the end"; AWS_ACCESS_KEY_ID=ann AWS_SECRET_ACCESS_KEY=secret AWS_DEFAULT_REGION=us-east-1 aws --endpoint-url http://localhost:9000 s3 ls s3://my-bucket --recursive
say "end"
