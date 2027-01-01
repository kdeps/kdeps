---
title: Company network
description: Use kdeps behind the proxy of a company, with the certificate of the company, on your computer and in an image.
searchWords: self-signed certificate ca certificate proxy corporate firewall
---

# Company network

Many companies let computers reach the internet only through a proxy. Some of these proxies also open each HTTPS connection to examine it, and then give a certificate of the company in place of the real one.

kdeps needs two settings for that. They count for kdeps and for the programs that it starts: Python steps and their packages, `curl`, `git` and Node.

## Set the proxy

```bash
kdeps config --set network.proxy=http://proxy.example.com:8080
```

When `HTTPS_PROXY` is set in your shell, kdeps uses that and you can skip this step. Ask your IT department for the address, or look in the network settings of your computer.

For a proxy with a login, keep the password in the [secret store](/workflow/secrets):

```bash
kdeps secret set --global proxy_password
kdeps config --set 'network.proxy=http://USER:${secret:proxy_password}@proxy.example.com:8080'
```

Write a special character of the password in its `%` form, such as `%40` for `@`.

## Reach hosts of the company directly

Name the hosts that kdeps must reach without the proxy, such as your own model server:

```bash
kdeps config --set network.no_proxy=.example.com,10.0.0.0/8
```

`.example.com` is each host below that name. The proxy never gets a request for your own computer (`localhost`), so local models work.

## Trust the certificate of the company

If an error says `This computer does not trust "Example Corp Root CA"`, the proxy opens HTTPS connections. Get the root certificate of your company from your IT department, or export it from your browser. Then name the file:

```bash
kdeps config --set network.ca_file=example-root-ca.pem
```

- PEM and DER files work (`.pem`, `.crt`, `.cer`).
- kdeps adds the certificate to those of the system. It does not turn a check off.
- For the programs that it starts, kdeps writes one file with all certificates, `~/.kdeps/cache/ca-bundle.pem`, and sets `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE`, `GIT_SSL_CAINFO`, `PIP_CERT`, `AWS_CA_BUNDLE` and `NODE_EXTRA_CA_CERTS`. A variable that you set yourself stays as it is.
- On Windows, kdeps sets only `NODE_EXTRA_CA_CERTS`, because Windows has no file with the certificates of the system. For the Python package `requests`, install [`pip-system-certs`](https://pypi.org/project/pip-system-certs/).

## Add the certificate to the browser

On Linux, the Chromium of a [`browser`](/workflow/resources/browser) step has its own list of certificates. Add yours one time (`certutil` is in the package `libnss3-tools`):

```bash
mkdir -p ~/.pki/nssdb
certutil -d sql:$HOME/.pki/nssdb -A -t C,, -n company -i example-root-ca.pem
```

## Check the network

```bash
kdeps doctor --verbose
```

```text
  [PASS] Network: reached codeload.github.com:443 through the proxy proxy.example.com:8080
  [PASS] Model downloads: reached huggingface.co:443
```

`Network` is the host of PyBot and of the parts of kdeps. `Model downloads` is the host of the local language models. On a computer with no Python 3, PyBot also needs `github.com` and `release-assets.githubusercontent.com`, or an installed `python3`. A proxy can allow one and refuse the other, so kdeps asks both.

Each line says when the proxy does not answer, needs a login, or shows a certificate that this computer does not trust, and gives the command that sets it right.

## Settings for one project

All agents of a computer share these settings. For one project, put the variables in its `.env`:

```bash
# .env
HTTPS_PROXY=http://proxy.example.com:8080
NO_PROXY=localhost,127.0.0.1,.example.com
KDEPS_CA_FILE=/etc/ssl/example-root-ca.pem
```

`KDEPS_CA_FILE` is `network.ca_file`. One `http_request` step can use a different proxy or certificate: see [`proxy` and `tls`](/reference/resources/http-client).

## Docker images

`kdeps build` and `kdeps model-server build` use both settings:

- The steps of the build use the proxy. The image does not keep its address or its password.
- The image has your certificate, and trusts it.

A proxy on this computer (`127.0.0.1`) does not work in a build, because the build runs in its own container. Give it an address that containers can reach. With Docker Desktop, that is `http://host.docker.internal:PORT`.

The Docker daemon downloads the base images itself, with its own settings. See [Daemon proxy configuration](https://docs.docker.com/engine/daemon/proxy/).

Give the proxy to a container when you start it:

```bash
docker run -e HTTPS_PROXY=http://proxy.example.com:8080 myagent:1.0.0
```

In Kubernetes, put the same variable in the `env` of the container.

## What does not use the proxy

- Databases and email (SMTP and IMAP) connect directly. A proxy for web pages does not pass them on.
- A computer that cannot reach the internet at all installs from a [mirror](/reference/start/installation#computers-with-no-internet).

## See also

- [Allowed hosts](/reference/workflow/configuration#allowed-hosts) - limit the hosts that an agent connects to
- [Global settings](/reference/advanced-config#company-network-network) - the `network` keys
- [Troubleshooting](/reference/troubleshooting)
