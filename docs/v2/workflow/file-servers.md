---
title: Files on a server
description: Make an agent that fetches files from an SFTP, FTP or WebDAV server or an S3 bucket, works with them, and sends files back.
searchWords: sftp ftp ftps s3 bucket minio r2 cloud storage webdav nextcloud owncloud upload download transfer remote file server self-signed certificate company
---

# Files on a server

A supplier puts its orders on an SFTP server. A shop keeps its pictures in an S3 bucket. A team shares a folder on Nextcloud. An agent can list, fetch, send, move and delete such files. It needs no Python package and no other program.

| You want | Use |
|---|---|
| See the files on the server | [`file_server_list`](#list-the-files) |
| Fetch files into a folder | [`file_server_get`](#fetch-files) |
| Send files | [`file_server_put`](#send-files) |
| Put a file in another folder when you are done | [`file_server_move`](#move-and-delete) |
| Delete files, for example the old ones | [`file_server_delete`](#move-and-delete) |
| Start a run for each new file | [A listener](#work-with-each-new-file) |
| Try it without the server | [`FILE_SERVER_URL=./test-server`](#try-it-without-the-server) |

## Set the server

Give kdeps the address and the sign-in one time, in the `.env` file of the project:

```bash
# .env
FILE_SERVER_URL=sftp://files.example.com/out
FILE_SERVER_USERNAME=ann
FILE_SERVER_PASSWORD=the password
```

Or use the [vault](/workflow/secrets) for each of them: `kdeps secret set file_server_password`. The address begins with the kind of the server:

| Server | `FILE_SERVER_URL` |
|---|---|
| SFTP | `sftp://files.example.com` |
| FTP with encryption | `ftps://files.example.com`, or `ftps://files.example.com:990` when the provider says "implicit TLS" (in a release after 3.48.0). For implicit TLS on a different port, add `?encryption=implicit` |
| FTP without encryption | `ftp://files.example.com?encryption=none` |
| Nextcloud and other WebDAV servers | `https://cloud.example.com/remote.php/dav/files/ann` |
| Amazon S3 | `s3://my-bucket` |
| Cloudflare R2, MinIO, Google Cloud Storage and others that know S3 | `s3://my-bucket?endpoint=https://ACCOUNT.r2.cloudflarestorage.com` |
| A folder on this computer, for a test | `./test-server` |

A folder in the address, such as `/out`, is where all paths begin. An agent cannot go above it. Without a folder, a path begins where the sign-in ends.

### SFTP

The first connection stops with the key of the server:

```text
kdeps does not know the server files.example.com:22 yet. Its key is SHA256:R4Mz...
Ask the owner of the server if this is correct, then set FILE_SERVER_HOST_KEY=SHA256:R4Mz...
```

Add that line to `.env`. If `ssh` on this computer knows the server (`~/.ssh/known_hosts`), kdeps knows it too.

To sign in with a key in place of a password, set the path of the private key:

```bash
# .env
FILE_SERVER_KEY_FILE=~/.ssh/id_ed25519
FILE_SERVER_KEY_PASSPHRASE=the passphrase      # only if the key has one
```

In a container, `FILE_SERVER_KEY` can hold the text of the key. Without a password and a key, kdeps tries the usual keys in `~/.ssh`.

### S3

The username is the access key ID, and the password is the secret access key. Without them, kdeps uses the AWS settings of the computer: `AWS_ACCESS_KEY_ID`, `~/.aws` or the role of the machine.

- kdeps finds the region of an Amazon bucket. For another service, add `&region=NAME` if the service needs it.
- For a bucket that everybody can read, add `?public=true`. It needs no key.
- One file can be 5 GiB.

### More than one server

Put a name in the settings, and give that name to the step as `server`:

```bash
# .env
FILE_SERVER_SUPPLIER_URL=sftp://ann@files.example.com/out
FILE_SERVER_SUPPLIER_PASSWORD=the password
FILE_SERVER_ARCHIVE_URL=s3://my-archive
```

```yaml
with:
  server: supplier
```

## List the files

```yaml
# resources/list.yaml
actionId: list
component:
  name: file_server_list
  with:
    path: orders/*.csv
```

`get('list').files` is a list in the order of the paths:

```json
[{"path": "orders/monday.csv", "name": "monday.csv", "size": 5120, "modified": "2027-01-04T08:00:00Z"}]
```

- `path` is a folder (`orders`), one file, or a pattern for the names of files (`orders/*.csv`). Without it, the list has the folder in the address.
- `get('list').folders` has the folders. `recursive: true` also lists the files in them.
- `min_age: 5m` leaves out a file that changed less than five minutes ago. Use it if somebody sends large files that are not complete at once.
- The answer has up to 1,000 files, or `limit`. `more` is `true` if there are more.
- The newest file is `last(sortBy(get('list').files, 'modified'))`.

## Fetch files

```yaml
# resources/fetch.yaml
actionId: fetch
component:
  name: file_server_get
  with:
    path: orders/*.csv
    save_to: inbox
```

`get('fetch').paths` has the places of the files on this computer, such as `inbox/monday.csv`. The next step can read them:

<div v-pre>

```yaml
# resources/total.yaml
actionId: total
flow:
  requires: [fetch]
component:
  name: table_query
  with:
    files: "{{ get('fetch').paths }}"
    query: SELECT customer, SUM(amount) AS total FROM monday GROUP BY customer
```

</div>

- The files stay on the server.
- A file that is in the folder already with the same size and time is not fetched again. `get('fetch').new` has only the files that this run fetched, so a second run can skip the others.
- If no file fits a pattern, `count` is 0 and the step goes on. If a path without `*` is not there, the step fails and names the files that are.
- On a day without a file, let the next step do nothing:

```yaml
# resources/total.yaml (part)
validations:
  skip:
    - get('fetch').count == 0
```

## Send files

<div v-pre>

```yaml
# resources/send.yaml
actionId: send
component:
  name: file_server_put
  with:
    files: [out/report.pdf]
    to: "reports/report-{{ formatDate(now()) }}.pdf"
```

</div>

- `files` is a list of paths, patterns (`out/*.pdf`) and folders. A folder goes with its name and all its files.
- `to` is a folder on the server (`reports/`), or for one file its new name. kdeps makes a folder that is not there.
- If a file is on the server already, the step fails and changes nothing. To replace it, set `overwrite: true`.
- A person who looks at the server sees a file only when it is complete.

## Move and delete

Put a file in another folder after you worked with it. Then the next run does not see it, and you can find it again:

```yaml
# resources/done.yaml
actionId: done
component:
  name: file_server_move
  with:
    path: orders/monday.csv
    to: done/
```

`file_server_delete` deletes files for good. This step keeps the last 30 days:

```yaml
# resources/clean.yaml
actionId: clean
component:
  name: file_server_delete
  with:
    path: done/*
    min_age: 30d
```

## Work with each new file

A listener looks at the server every five minutes. Each new or changed file starts one run, and the fields of the file are the input:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: shop-orders
  version: 1.0.0
  targetActionId: done
deploy:
  input:
    listen:
      - id: orders
        poll:
          tool: file_server_list
          every: 5m
          with: { path: orders/*.csv, min_age: 1m }
          items: files
          watch: { id: path, value: modified }
```

```yaml
# resources/fetch.yaml
actionId: fetch
component:
  name: file_server_get
  with:
    path: "{{ input('path') }}"
    save_to: inbox
```

```yaml
# resources/done.yaml
actionId: done
flow:
  requires: [fetch]             # and the steps that work with the file
component:
  name: file_server_move
  with:
    path: "{{ input('path') }}"
    to: done/
```

</div>

The files that are there at the first look start no run. `kdeps run --tick orders` starts one for each of them. See [Watch for changes](/workflow/watch).

## Let a chat use the server

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('message') }}"
  loop:
    tools: [file_server_list, file_server_get, table_query]
```

</div>

Keep a model that calls tools, such as `ministral3` or `qwen3.5:4b`. With no model set, PyBot answers, and it calls no tools.

The model gives only a path. The address and the password stay in your settings, so a model cannot send them to another server. Give the chat only the tools that it needs: this one reads, and cannot send, move or delete.

## Try it without the server

A folder can take the place of the server. Nothing leaves this computer:

::: code-group

```bash [macOS or Linux]
mkdir -p test-server/orders && cp example.csv test-server/orders/
FILE_SERVER_URL=./test-server kdeps run
```

```powershell [Windows (PowerShell)]
mkdir test-server/orders
cp example.csv test-server/orders/
$env:FILE_SERVER_URL = "./test-server"
kdeps run
```

:::

## Errors

| Message | What to do |
|---|---|
| `Its key is SHA256:... Ask the owner of the server` | Compare the key with the owner of the server, then set `FILE_SERVER_HOST_KEY` |
| `has another key`, `this can be an attack` | Do not sign in. Ask the owner of the server if the key is new |
| `the server refused the sign-in` | Check `FILE_SERVER_USERNAME` and `FILE_SERVER_PASSWORD` |
| `this is not a private key of OpenSSH` | Change a `.ppk` file of PuTTY with `puttygen KEY.ppk -O private-openssh -o KEY` |
| `is on the server already` | Set `overwrite: true`, or give the file another name |
| `ftp:// sends the password without encryption` | Write `ftps://`, or add `?encryption=none` |
| `takes only encrypted connections` | Write `ftps://` in place of `ftp://` |
| `the certificate of the server ... is not from an authority that this computer knows` | Set [`network.ca_file`](/workflow/company-network) to the certificate of the server or the company |

## Read next

- [Combine and clean tables](/workflow/tables) - work with the CSV and Excel files that you fetched
- [Zip files and saved emails](/workflow/zip-and-email) - unpack an archive, or make one to send
- [Watch for changes](/workflow/watch) - what a listener compares, and how to try it
- [Connectors](/workflow/resources/connectors) - Slack, GitHub, Notion and others
