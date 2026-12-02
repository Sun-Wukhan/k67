# K67

**K9s brought a dog. K67 brought a cat.**

A cute, funny, AI-allowed Kubernetes CLI. Your cluster, but it purrs
when it is happy.

```
/\_/\
( o.o )
 > ^ <
```

## Status

v0.5.0 — Scrolling + compact header, 2026-12-01. (v0.4 Real LLM support, v0.3 Fun Pack, v0.2 Sifu edition, v0.1 built 2026-11-27.) Working TUI, demo cluster built in, real
clusters through your existing `kubectl` when one is reachable.

## Just run it: k67

```sh
k67
```

Bare `k67` opens the interactive console, like k9s: you land in the
pods view and drive everything from the keyboard. No Kubernetes
context found? It automatically uses the built-in demo cluster, so
it works on any machine. `1`–`5` switch views, `j`/`k` and
`pgup`/`pgdn` scroll, `q` quits. `--once <view>` remains the
one-shot scripting mode (print one view and exit). Short terminals —
an editor's integrated panel, say — are handled automatically: the
header compacts to one line and the list becomes a scrolling window.

## Run it

```sh
# Demo cluster (no Kubernetes needed — the cat brought its own pods)
./k67 --demo

# Real cluster (uses your kubeconfig via kubectl)
./k67 --namespace default

# One-shot, non-interactive (good for piping and screenshots)
./k67 --demo --once pods
./k67 --demo --once "diagnose CrashLoopBackOff"
```

Build from source (Go 1.23+):

```sh
go build -o k67 .
go test ./...
```

## Keys

| Key | Action |
| --- | --- |
| `1`–`5` | Pods / Deployments / Services / Nodes / Events |
| `j` / `k` | Move |
| `PgUp` / `PgDn` | Move by a page (the list scrolls in short terminals) |
| `g` / `G` | Jump to first / last row |
| `a` | Ask K67 — diagnose the selected resource |
| `l` | Logs (redacted locally before display) |
| `s` | Scale a Deployment — preview first, `y` to confirm |
| `x` | Delete a Pod — preview first, `y` to confirm |
| `t` | Theme: Cat Café → Moonlight Cat → Space Cat → Stern Mode |
| `v` | Spinner zoo: slash → yarn → paws → fish → moon |
| `p` / `m` | Pet Sifu / meow |
| `/` | Filter |
| `?` | Help |
| `q` | Quit |

## Sifu, the cat

The mascot is a cat on purpose: K9 is a dog, and this is the rival.
His name is **Sifu** — a master. He **talks**: a speech bubble beside
him carries his read on the cluster ("Again it falls. Again we watch.
A crash loop is a lesson repeated until learned."), his mouth
animates while he speaks, and while he is thinking in the Ask panel
the slash spins beside him: `/ - \ |`.

States: `( o.o )` purring, `( @.@ )` dizzy (crash loops), `( -.- ) zZ`
sleepy, `( O.O )` alarmed. Stern Mode hides Sifu and the jokes,
for screen shares and serious rooms.

## Use your own LLM (v0.4)

Ask K67 can consult **your** model. K67 has no server and no keys of
its own: requests go directly from your machine to the provider you
choose, and the context is redacted locally before anything is sent.

```sh
# Local model, no key at all (Ollama running on your machine)
K67_LLM=ollama ./k67

# OpenAI
K67_LLM=openai OPENAI_API_KEY=sk-... ./k67

# Anthropic
K67_LLM=anthropic ANTHROPIC_API_KEY=sk-ant-... ./k67

# Any OpenAI-compatible endpoint (vLLM, LM Studio, a company gateway)
K67_LLM=compatible K67_LLM_BASE_URL=https://your-endpoint/v1 K67_LLM_API_KEY=... ./k67
```

Or persist it in `~/.k67/config.yaml`:

```yaml
llm: ollama
model: llama3.1
# base_url: http://localhost:11434
# api_key: ...        # or use the env vars above
```

Environment variables win over the file. `K67_MODEL` picks the model.
Check your setup any time with `./k67 llm-check` — it prints the
provider, model, and whether a key is present. Never the key.

**The flow:** press `a` and K67 first shows you *exactly what will be
sent* (already redacted). Enter sends it, Esc keeps everything local.
Sifu thinks (spinner turning), the answer comes back grounded in the
context, and the local playbook is always shown as the fallback. The
LLM never sees your kubeconfig, never holds cluster credentials, and
never executes anything. No LLM configured? The local playbooks work
exactly as before.

## The Fun Pack (v0.3)

- **Typewriter Sifu** — his speech bubble types itself out, mouth moving
- **Spinner zoo** — press `v`: slash, yarn, paws, fish, moon
- **Pod nicknames** — a "SIFU CALLS IT" column: the crash looper is
  Sir Tripsalot, the OOM pod is Snack Overflow, the pending pod is
  Still Choosing a Sofa. Cosmetic only; real names are never touched
- **Celebrations** — a fully healthy view earns Sifu a happy spin
- **Costumes** — Sifu wears the theme: apron, wizard hat, astronaut helmet
- **`k67 pet` / `k67 meow`** — petting persists a purr counter in
  `~/.k67/purrs`. Useless. Essential. (In the TUI: `p` and `m`)
- **An easter egg** — try filtering for a dog

## Install

```sh
# Anyone, with Go:
go install github.com/Sun-Wukhan/k67@latest

# Or grab a binary from the GitHub Releases page (macOS, Linux, Windows).
```

## Ask K67 and safety

- v0.1's Ask K67 is a **local rule engine**: playbooks for
  CrashLoopBackOff, ImagePullBackOff, Pending, OOMKilled, and
  restart-looping Running pods. No network, no API key, nothing
  leaves the machine. Cloud/local-model providers plug in behind
  the same interface in the next phase.
- A local **redactor** scrubs secret-shaped text (passwords, tokens,
  bearer headers, cloud keys, private keys, emails) from anything
  displayed or destined for an AI. It is covered by adversarial
  unit tests; a leak is a release blocker.
- **Every mutation goes through a preview.** `y` confirms, any
  other key cancels. The AI proposes; K67's deterministic code and
  the human dispose.
- RBAC is the ceiling: K67 can only do what your own kubectl
  identity can do.

## Layout

- `main.go` — Bubble Tea TUI, cat, themes
- `data.go` — providers: demo cluster + kubectl (real cluster)
- `diagnose.go` — Ask K67 playbooks
- `redact.go` — the redactor
- `k67_test.go` — redactor, playbook, demo-data, and cat tests
- `SPEC.md` — the full product spec (v0.1, cat addendum included)
- `mockups/` — design screenshots

## Roadmap from the spec

client-go provider (replacing the kubectl bridge), OpenAI /
Anthropic / Ollama providers behind the redactor, Draft-a-fix
diffs, ConfigMap/Secret browsing (values gated), Helm view,
multi-pod log aggregation.

Licence: Apache-2.0 (per spec decision default).
