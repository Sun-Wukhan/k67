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

v0.3.0 — Fun Pack, 2026-11-30. (v0.2.0 Sifu edition, v0.1 built 2026-11-27.) Working TUI, demo cluster built in, real
clusters through your existing `kubectl` when one is reachable.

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
