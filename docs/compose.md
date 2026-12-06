# Watching Docker Compose (and multitail-style streams)

Faultline does not replace `docker logs` or invent a multi-service correlation engine. It watches streams you already have and groups duplicates with jump-to-source.

## Recommended: command source

```yaml
sources:
  - name: compose
    type: command
    path: docker compose logs -f --no-color
    parser: generic
```

`docker compose logs -f` prints per-service lines on stdout. Point Faultline at that command from the project directory that contains `compose.yaml`.

## File recipe with `tee`

When you want a stable on-disk path (or to share with multitail / an AI agent run):

```bash
mkdir -p logs
docker compose logs -f --no-color api 2>&1 | tee logs/api.log
```

```yaml
sources:
  - name: api
    type: generic
    path: logs/api.log
```

Default Compose logging often stays inside Docker’s logging driver (`docker logs`) rather than a host file — prefer `docker compose logs` or an explicit `tee` instead of guessing container log paths.

## Agent / CI secondary story

If Cursor or Claude Code fails a test run, watch the log you already wrote:

```bash
npm test 2>&1 | tee logs/test.log
```

```yaml
sources:
  - name: tests
    type: command
    path: npm test
    parser: testrunner
```

Faultline does not read undocumented IDE agent transcript files.
