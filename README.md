# claude-go-developer

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Claude Code](https://img.shields.io/badge/Claude_Code-subagent_%2B_skills-D97757?logo=claude&logoColor=white)](https://claude.com/claude-code)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Last commit](https://img.shields.io/github/last-commit/semirm-dev/claude-go-developer)](https://github.com/semirm-dev/claude-go-developer/commits/main)

A Claude Code subagent (`go-developer`) and the Go skills it uses. They cover my Go guidelines plus playbooks for concurrency, memory, Gin servers, SPA auth, gRPC and Kubernetes operators.

```
agents/go-developer.md      the subagent; preloads go-guidelines, loads topic skills on demand
skills/go-guidelines/       naming, structs, interfaces, errors, dependencies, layout
skills/go-concurrency/      goroutine lifecycle, channels, worker pool, pipeline, errgroup
skills/go-memory/           pprof, GOGC/GOMEMLIMIT, boxing, slices/maps, sync.Pool
skills/go-gin-server/       timeouts, shutdown, middleware, handlers, handler tests
skills/go-spa-auth/         access/refresh tokens, CSRF, OAuth + PKCE
skills/go-grpc/             buf, proto evolution, servers, streaming
skills/go-k8s-operators/    CRDs, reconcile, status, finalizers, testing
```

Each skill has a `SKILL.md` and reference code in `references/`. That folder is its own Go module, so you can build it on its own:

```bash
cd skills/go-concurrency/references
go vet ./... && go test ./...
```

## Install

### Option 1: symlink (recommended)

Edits you make in `~/.claude` land in this repo, so you can commit them.

```bash
git clone git@github.com:semirm-dev/claude-go-developer.git ~/workspace/claude-go-developer
cd ~/workspace/claude-go-developer
mkdir -p ~/.claude/agents ~/.claude/skills
ln -s "$PWD/agents/go-developer.md" ~/.claude/agents/
for s in skills/go-*; do ln -s "$PWD/$s" ~/.claude/skills/; done
```

### Option 2: copy

```bash
git clone git@github.com:semirm-dev/claude-go-developer.git
cd claude-go-developer
mkdir -p ~/.claude/agents ~/.claude/skills
cp agents/go-developer.md ~/.claude/agents/
cp -R skills/go-* ~/.claude/skills/
```

### Per project only

To limit them to one project, put them in that project's `.claude/` folder instead of `~/.claude/`:

```bash
mkdir -p .claude/agents .claude/skills
cp /path/to/claude-go-developer/agents/go-developer.md .claude/agents/
cp -R /path/to/claude-go-developer/skills/go-* .claude/skills/
```

## Update

### If you used symlinks

```bash
cd ~/workspace/claude-go-developer
git pull
ln -sfn "$PWD/agents/go-developer.md" ~/.claude/agents/
for s in skills/go-*; do ln -sfn "$PWD/$s" ~/.claude/skills/; done
```

Changes to existing skills arrive with `git pull`. The `ln` lines are for new skills, which have no link yet. They're safe to run every time.

If a skill was renamed or removed, its old link stays behind and points to nothing. This lists such links, so you can `rm` them:

```bash
find -L ~/.claude/agents ~/.claude/skills -maxdepth 1 -type l
```

### If you copied the files

Run `git pull` in your clone, then the two `cp` lines from the install step again. Files that were removed from this repo stay in `~/.claude` until you delete them.

Either way, start a new Claude Code session afterwards.

## Check it works

Start a new Claude Code session, then:

- run `/agents`: `go-developer` should be listed
- the `go-*` skills should appear in the session's skill list (or ask "which Go skills do you have?")

## Notes

- The references pass `go vet` and `go test -race`.
- The `g4-testing` operator tests need a local Kubernetes API server. Install `setup-envtest` and point the tests at it, from `skills/go-k8s-operators/references`:

  ```bash
  go install sigs.k8s.io/controller-runtime/tools/setup-envtest@latest
  KUBEBUILDER_ASSETS="$(setup-envtest use -p path)" go test ./...
  ```
- The generated gRPC and operator code is included. After changing a `.proto` file or a CRD struct, generate it again with `buf generate` or `controller-gen` (see the skill).

## License

[MIT](LICENSE)
