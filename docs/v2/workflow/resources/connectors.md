# Connectors

A connector is a component for one web service. It fixes the host and the auth, so a step names only the API path. Each connector reads its token from the environment or from the [vault](/workflow/secrets).

```text
component: github_get -> token (env or vault) -> https://api.github.com/PATH -> JSON
```

```yaml
# resources/issues.yaml  (kdeps secret set github_token, one time)
actionId: issues
component:
  name: github_get                    # GET; github_post creates issues, github_patch closes them
                                      # Slack, Notion, Airtable, Stripe and Jira work the same way
  with:
    path: repos/OWNER/REPO/issues?state=open
    pages: 5                          # all pages of the list, up to 5
```

To read an issue or a pull request in a short form, and to answer it, use `github_read` and `github_answer`: see [GitHub issues and pull requests](/workflow/github).

## Your own connector

`kdeps add connector crm` writes `components/crm/tool.yaml`: the address, the token and the inputs of a service of your own. Steps, chats and agent loops of the project then call it by its name. See [Your own connector](/reference/resources/connectors#your-own-connector).

When the service has an OpenAPI file, `kdeps add openapi` writes this file for you: see [Use an API from its documentation](/workflow/use-an-api#use-an-openapi-file).

## Read next

- [Connectors reference](/reference/resources/connectors) - every connector, its token and its tool tier
- [Secrets](/workflow/secrets) - store a token in the encrypted vault
- [HTTP client](/workflow/resources/http-client) - any other HTTP API
