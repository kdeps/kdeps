#!/usr/bin/env bash
# Temporary: follows guide pages against real services on a Linux runner.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../../.." && pwd)
. "$here/lib.sh"; . "$here/sql.sh"; . "$here/files.sh"; . "$here/email.sh"
work=$(mktemp -d); cd "$work"
export HOME="$work/home"; mkdir -p "$HOME"
say "kdeps of this branch"; (cd "$repo" && go build -o "$work/bin/kdeps" .) ; export PATH="$work/bin:$PATH"; kdeps --version

say "services"
docker run -d --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 postgres:17 >/dev/null
docker run -d --name my -e MYSQL_ROOT_PASSWORD=secret -e MYSQL_DATABASE=shop -p 3306:3306 mysql:8 >/dev/null
docker run -d --name maria -e MARIADB_ROOT_PASSWORD=secret -e MARIADB_DATABASE=shop -p 3307:3306 mariadb:11 >/dev/null
docker run -d --name ms -e ACCEPT_EULA=Y -e MSSQL_SA_PASSWORD='Secret-12345' -p 1433:1433 mcr.microsoft.com/mssql/server:2022-latest >/dev/null
docker run -d --name ora -e ORACLE_PASSWORD=secret -p 1521:1521 gvenzl/oracle-free:slim-faststart >/dev/null
docker run -d --name mail -e GREENMAIL_OPTS='-Dgreenmail.setup.test.all -Dgreenmail.hostname=0.0.0.0 -Dgreenmail.auth.disabled' -p 3025:3025 -p 3143:3143 greenmail/standalone:2.1.2 >/dev/null
docker run -d --name sftp -p 2222:22 atmoz/sftp ann:secret:1001:100:out >/dev/null
docker run -d --name ftp -e FTP_USER=ann -e FTP_PASS=secret -p 20-21:20-21 -p 40000-40009:40000-40009 garethflowers/ftp-server >/dev/null
docker run -d --name minio -e MINIO_ROOT_USER=minioadmin -e MINIO_ROOT_PASSWORD=minioadmin -p 9000:9000 quay.io/minio/minio server /data >/dev/null
docker run -d --name dav -e AUTH_TYPE=Basic -e USERNAME=ann -e PASSWORD=secret -p 8081:80 bytemark/webdav >/dev/null
wait_log() { for i in $(seq 1 90); do docker logs "$1" 2>&1 | grep -q "$2" && { echo "$1 ready after $((i*2)) s"; return; }; sleep 2; done; echo "$1 NOT ready"; docker logs "$1" 2>&1 | tail -5; }
wait_log pg 'database system is ready to accept connections'
wait_log my 'ready for connections.*port: 3306'
wait_log maria 'ready for connections'
wait_log ms 'Recovery is complete'
wait_log ora 'DATABASE IS READY TO USE'
wait_log mail 'Starting GreenMail standalone\|started'
wait_log minio 'API:'
sleep 5; docker ps --format '{{.Names}} {{.Status}}'
AWS_ACCESS_KEY_ID=minioadmin AWS_SECRET_ACCESS_KEY=minioadmin AWS_DEFAULT_REGION=us-east-1 aws --endpoint-url http://localhost:9000 s3 mb s3://my-bucket

# ---------- SQL: the connection strings of the reference table, placeholders $1 ? :1
sqlrun() { say "sql: $1"; local d="sql-$1"; sql_case "$d" "$3"; KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="$2" run1 "$d"; }
sqlrun postgres  'postgres://postgres:secret@localhost:5432/postgres' 'CREATE TABLE IF NOT EXISTS orders (id SERIAL PRIMARY KEY, item TEXT, quantity INT)'
sqlrun mysql     'mysql://root:secret@localhost:3306/shop' 'CREATE TABLE IF NOT EXISTS orders (id INT AUTO_INCREMENT PRIMARY KEY, item VARCHAR(50), quantity INT)'
sqlrun mariadb   'mysql://root:secret@localhost:3307/shop' 'CREATE TABLE IF NOT EXISTS orders (id INT AUTO_INCREMENT PRIMARY KEY, item VARCHAR(50), quantity INT)'
sqlrun sqlserver 'sqlserver://sa:Secret-12345@localhost:1433?database=master' 'CREATE TABLE orders (id INT IDENTITY PRIMARY KEY, item VARCHAR(50), quantity INT)'
sqlrun oracle    'oracle://system:secret@localhost:1521/FREEPDB1' 'CREATE TABLE orders (id NUMBER GENERATED ALWAYS AS IDENTITY PRIMARY KEY, item VARCHAR2(50), quantity NUMBER)'

# ---------- Store data: the order API of the page on each server
python3 - "$repo/docs/v2/workflow/databases.md" "$work/db-page.md" <<'P'
import sys
t = open(sys.argv[1]).read(); open(sys.argv[2], 'w').write(t[:t.index('## Change a part of a row')])
P
orders() { # NAME CONNECTION SETUP-SQL
  say "databases page: order API on $1"
  local d="orders-$1"; python3 "$repo/tests/e2e/realmodel/page_project.py" "$work/db-page.md" "$d"
  export KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="$2" KDEPS_API_AUTH_TOKEN=tok
  ( cd "$d"; wfmake=$(mktemp -d); wf "$wfmake" setup make; printf 'actionId: make\ncomponent:\n  name: sql\n  with:\n    connectionName: main\n    query: "%s"\n' "$3" > "$wfmake/resources/make.yaml"; run1 "$wfmake" | tail -3
    kdeps validate 2>&1 | tail -3
    kdeps run > run.log 2>&1 & pid=$!
    for i in $(seq 1 60); do grep -q 'Server ready' run.log && break; sleep 1; done
    curl -s -X POST http://localhost:16395/orders -H "Authorization: Bearer tok" -H "Content-Type: application/json" -d '{"item": "pen", "quantity": 2}'; echo
    curl -s http://localhost:16395/orders/1 -H "Authorization: Bearer tok"; echo
    curl -s http://localhost:16395/orders -H "Authorization: Bearer tok"; echo
    kill $pid; wait $pid 2>/dev/null; grep -i 'error\|fail' run.log | head -5 )
  unset KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION KDEPS_API_AUTH_TOKEN
}
docker exec my mysql -uroot -psecret shop -e 'DROP TABLE IF EXISTS orders; CREATE TABLE orders (id INT AUTO_INCREMENT PRIMARY KEY, item TEXT NOT NULL, quantity INT NOT NULL DEFAULT 1, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)' 2>&1 | grep -v Warning
orders mysql-with-table 'mysql://root:secret@localhost:3306/shop' 'SELECT 1'
docker exec maria mariadb -uroot -psecret shop -e 'DROP TABLE IF EXISTS orders; CREATE TABLE orders (id INT AUTO_INCREMENT PRIMARY KEY, item TEXT NOT NULL, quantity INT NOT NULL DEFAULT 1, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)'
orders mariadb 'mysql://root:secret@localhost:3307/shop' 'SELECT 1'

# ---------- Email: send, read, mark as read, filters, a wrong folder
say "email: send with an attachment"; email_send_case e-send; run1 e-send
say "email: read unread, mark_read, save_to"; email_read_case e-read $'unread: true\nmark_read: true\nsave_to: data/in'; run1 e-read; ls -l e-read/data/in 2>&1
say "email: read unread again (expect none)"; email_read_case e-read2 'unread: true'; run1 e-read2
say "email: the reference example (subject, since, save_to)"; email_read_case e-read3 $'subject: invoice\nsince: 7d\nsave_to: data/invoices'; run1 e-read3
say "email: a wrong folder"; email_read_case e-read4 'folder: Invoices'; run1 e-read4
say "email: EMAIL_SAVE_TO"; EMAIL_SAVE_TO=out/emails run1 e-send; ls -l e-send/out/emails 2>&1

say "email: the listener project of the page"
python3 - "$repo/docs/v2/workflow/resources/email.md" "$work/mail-page.md" <<'P'
import sys
t = open(sys.argv[1]).read(); open(sys.argv[2], 'w').write(t[t.index('## Answer each new email'):])
P
python3 "$repo/tests/e2e/realmodel/page_project.py" "$work/mail-page.md" inbox; email_env inbox ann@example.com
(cd inbox && kdeps validate 2>&1 | tail -4)
python3 - <<'P'
import smtplib
from email.message import EmailMessage
m = EmailMessage(); m['From'] = 'bob@example.com'; m['To'] = 'ann@example.com'; m['Subject'] = 'Question about order 7'
m['Message-ID'] = '<q7@example.com>'; m.set_content('Hello, when does order 7 arrive?')
smtplib.SMTP('localhost', 3025).send_message(m); print('bob sent a question')
P
(cd inbox && timeout 45 kdeps run > run.log 2>&1; echo "[exit $?] after the time limit"; grep -v '^\s*$' run.log | tail -25 | cut -c1-300)
python3 - <<'P'
import imaplib, email
for who in ('bob@example.com', 'ann@example.com'):
    c = imaplib.IMAP4('localhost', 3143); c.login(who, 'secret'); c.select('INBOX')
    _, ids = c.search(None, 'ALL')
    for i in ids[0].split():
        _, d = c.fetch(i, '(FLAGS BODY.PEEK[HEADER.FIELDS (SUBJECT FROM IN-REPLY-TO)])')
        print(who, 'has:', d[0][0].decode()[:40], ' '.join(d[0][1].decode().split()))
P

# ---------- File servers: the five steps of the page on each kind of server
fs() { say "file server: $1"; local d="fs-$1"; files_case "$d"; printf '%s\n' "${@:2}" > "$d/.env"; run1 "$d"; ls "$d/inbox" 2>&1; }
fs sftp-first 'FILE_SERVER_URL=sftp://localhost:2222/out' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret'
key=$(grep -o 'FILE_SERVER_HOST_KEY=SHA256:[A-Za-z0-9+/=]*' fs-sftp-first/.run.log | head -1); echo "line of the message: $key"
fs sftp 'FILE_SERVER_URL=sftp://localhost:2222/out' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret' "$key"
fs sftp-user-in-url 'FILE_SERVER_URL=sftp://ann@localhost:2222/out' 'FILE_SERVER_PASSWORD=secret' "$key"
fs ftp-plain-refused 'FILE_SERVER_URL=ftp://localhost' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret'
fs ftp 'FILE_SERVER_URL=ftp://localhost?encryption=none' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret'
fs s3-minio 'FILE_SERVER_URL=s3://my-bucket?endpoint=http://localhost:9000' 'FILE_SERVER_USERNAME=minioadmin' 'FILE_SERVER_PASSWORD=minioadmin'
fs webdav 'FILE_SERVER_URL=http://localhost:8081' 'FILE_SERVER_USERNAME=ann' 'FILE_SERVER_PASSWORD=secret'
say "end"
