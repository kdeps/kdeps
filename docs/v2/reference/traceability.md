# Traceability: resources, docs, and tests

This page ties each resource kind to its docs page and to the tests that check it. A test (`TestResourceTraceability` in `traceability_test.go`) reads the table below. It fails when a resource kind has no row, a row names a kind that does not exist, a docs page differs from the one kdeps publishes, a Go test path has no tests, or an end-to-end script is not run by `tests/e2e/e2e.sh`.

When you add a resource kind, add a row here in the same change.

| Resource | Docs | Unit or integration tests | End-to-end test |
|---|---|---|---|
| `chat` | `workflow/resources/llm.md` | `pkg/executor/llm` | `tests/e2e/test_workflow_chat_job.sh` |
| `httpClient` | `workflow/resources/http-client.md` | `pkg/executor/http` | `tests/e2e/test_http_client.sh` |
| `sql` | `workflow/resources/sql.md` | `tests/integration/executor/sql_component_integration_test.go` | `tests/e2e/test_examples_sql_advanced.sh` |
| `python` | `workflow/resources/python.md` | `pkg/executor/python` | `tests/e2e/test_features_python_executor.sh` |
| `exec` | `workflow/resources/exec.md` | `pkg/executor/exec` | `tests/e2e/test_features_exec.sh` |
| `agent` | `agencies/agent-resource.md` | `pkg/executor/engine_agent_test.go` | `tests/e2e/test_examples_agency.sh` |
| `component` | `agencies/component-resource.md` | `pkg/executor/engine_component_test.go` | `tests/e2e/test_example_components.sh` |
| `embedding` | `workflow/resources/embedding.md` | `pkg/executor/embedding` | `tests/e2e/test_features_embedding.sh` |
| `searchLocal` | `workflow/resources/search-local.md` | `pkg/executor/searchlocal` | `tests/e2e/test_features_search_local_executor.sh` |
| `loader` | `workflow/resources/loader.md` | `pkg/executor/loader` | `tests/e2e/test_loader_component.sh` |
| `vectorStore` | `workflow/resources/vector-store.md` | `pkg/executor/vectorstore` | `tests/e2e/test_vector_store_component.sh` |
| `apiResponse` | `workflow/resources/api-response.md` | `pkg/executor/context_output_http_test.go` | `tests/e2e/test_listen.sh` |

Docs paths are relative to `docs/v2`. Test paths are relative to the repository root.

## Related

- [Reliability](/reference/reliability): failure behaviour and the fault-injection test that checks it
- [Safety](/reference/safety): hazards, their controls, and the tests that check them
