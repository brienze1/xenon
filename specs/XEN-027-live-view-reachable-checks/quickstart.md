# Quickstart

1. `make bdd TAG=@run_live_steps`: all green.
2. `go test ./internal/integration/webservice/sandbox/...`: green.
3. `cd frontend && npm run check`: green.
4. By eye: run a folder whose pre-request script stores a library's text and whose requests evaluate
   it. Expand the running row. The folder step has no checks, the running line stays visible, and
   Not run checks show as one "N not run" line.
