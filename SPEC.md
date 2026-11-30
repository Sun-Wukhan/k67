# K67 — The Cute, AI-Allowed Kubernetes CLI
## Product spec v0.1

Status: spec only. Nothing built. Owner decisions are collected in section 14.
Addendum 2026-11-27 (Navid): mascot is a CAT, not a dog — a deliberate
counter to K9s (canine). Default theme is Cat Café. Build ordered the same day.
Name: K67 (confirmed by Navid, 2026-11-27). A deliberate, sillier successor
in spirit to K9s: same job, friendlier face, AI as a first-class citizen.

## 1. The idea in one paragraph

K9s made Kubernetes manageable from a terminal, but it is stern,
dense, and mute when something breaks: it shows you a CrashLoopBackOff
and leaves you to work out why. K67 does the same operational job —
browse, watch, log, describe, exec, fix — in a TUI that is visibly
cute and occasionally funny, with an AI assistant built into every
screen that can explain what you are looking at, summarise logs,
and draft the fix. The humour never hides severity, and the AI
never acts without a preview and an explicit confirmation.

Working line: "Your cluster, but it purrs when it is happy. K9s brought a dog; K67 brought a cat."

## 2. Positioning and non-goals

- **Not a K9s clone.** Original code, original UX. K9s (Apache-2.0)
  is a reference for the problem space only; no code, assets, or
  branding are copied. K67's identity is its own: cuter, AI-native.
- **Not a web dashboard.** Terminal-first, single binary, works over
  SSH, in tmux, and on a jump box with no browser.
- **Not an autonomous operator.** K67 is a co-pilot, not an agent
  let loose in a cluster. See the AI safety model (section 7), which
  is non-negotiable and shapes the whole product.
- **Not a replacement for kubectl.** K67 shells out to nothing it
  cannot show you: every action it takes is displayed as the exact
  kubectl-equivalent API call before it runs.

## 3. Who it is for

- Platform / DevOps / SRE engineers who live in a terminal and are
  tired of alt-tabbing between K9s, logs, and a chat window to ask
  an AI what an error means.
- Developers with occasional cluster access ("why is my pod pending?")
  who need explanations in plain language, not a wall of YAML.
- Small teams on local clusters (kind, minikube, k3s) learning
  Kubernetes, where the friendly tone lowers the fear factor.
- Navid's own use first: dogfood on local and cloud clusters before
  any public release.

Explicitly not for: air-gapped environments that forbid any AI
egress unless the local-model mode (section 7.4) is used; regulated
clusters where even redacted log egress is banned — K67 must detect
and respect a no-AI policy file rather than argue with it.

## 4. Core experience

### 4.1 The home screen
- Header: cluster name, context, namespace, Kubernetes version,
  and the mascot (section 6) reflecting overall cluster health at
  a glance: all-healthy, degraded, or "something is on fire".
- Body: a resource table (Pods by default) that live-updates via
  watch, with status rendered as icon + colour + plain text, never
  colour alone.
- Footer: key hints for the current screen only, a one-line funny-
  but-true status message ("12 pods, all behaving. Suspicious."),
  and token/cost counter when AI has been used in the session.
- Command bar (`:`) and filter bar (`/`) work exactly as terminal
  users expect; fuzzy search across names, labels, and statuses.

### 4.2 Resource views (MVP set in section 10)
Pods, Deployments, Services, Nodes, Namespaces, Events, ConfigMaps
(names and keys only by default), and Secrets (names only; values
never displayed or sent to AI — section 7.3). Each view supports:
sort, filter, describe (`d`), YAML (`y`, read-only in MVP), logs
(`l`, Pods), events tail, and jump-to-related (Pod → its Deployment,
Node, Service).

### 4.3 Actions
Read actions are instant and unconfirmed. Mutating actions that
exist in MVP — restart a Deployment, scale (with a typed target),
delete a Pod, cordon/uncordon a Node — all go through one path:
preview panel showing the exact change → explicit `y` confirmation
→ result + one-line undo hint where Kubernetes allows one
(e.g. previous replica count). No action is ever bound to a
single unconfirmed keystroke.

### 4.4 Logs
Live tail with follow, previous-container logs for crashed pods,
multi-pod log aggregation by label selector, pause/search/highlight,
and "Explain these logs" (`a` on a selection) handing the selected,
redacted lines to the AI panel.

## 5. Navigation and keybindings

Vim-flavoured, discoverable, and rebindable in config. Defaults:

| Key | Action |
| --- | --- |
| `:` | Command bar (`:pods`, `:deploy`, `:ns prod`, `:ctx`) |
| `/` | Filter current view |
| `a` | Ask K67 (AI panel, context = current selection) |
| `d` / `y` / `l` | Describe / YAML / Logs |
| `e` | Exec shell into container (with confirmation) |
| `f` | Port-forward wizard (shows local port, stops on exit) |
| `s` | Scale / restart actions menu (preview-first) |
| `t` | Theme picker |
| `?` | Help overlay for the current screen |
| `Esc` / `q` | Back / quit (quit confirms if forwards are running) |

Every screen must be fully usable with AI disabled and with no
network beyond the cluster API itself.

## 6. Cute and funny: the design system

This is a requirement, not decoration, and it has rules.

1. **The mascot.** A small ASCII/Unicode cat — the "K67 cat" —
   in the header. States: happy (healthy), sleepy (idle/no errors
   for a while), dizzy (crash loops present), wearing a tiny
   hard hat (a mutation is in progress), alarmed with ears up
   (cluster-scoped errors / node down). Mascot art is original,
   drawn for this project, in plain text so it renders anywhere.
2. **Tone rules.** Jokes live in loading spinners, empty states,
   success toasts, and the footer line. Jokes never appear in:
   error text, confirmation prompts, AI explanations of failures,
   or anything destructive. Severity is always stated first and
   plainly; a quip may follow, never replace, the fact.
   Example, done right: `Pod api-7d9f CrashLoopBackOff — 14 restarts.
   It keeps tripping over the same config. Details: d`
3. **Themes.** Lip Gloss styles with rounded borders and soft
   palettes. Launch themes: Cat Café (default, warm pink/cream),
   Moonlight Cat (soft purple), Space Cat (dark indigo), and Stern Mode
   (monochrome, no mascot animation, no quips) for work calls and
   screen shares. High-contrast theme included from MVP for
   accessibility; colour is never the only signal.
4. **Sound: off by default,** optional tiny terminal bell on
   long-running operation completion. No audio files in v1.
5. **Motion:** mascot animation pauses when the terminal is small,
   when `TERM` is dumb, or when the user sets `no_cute: true` —
   which keeps every feature and drops only the jokes/animation.

## 7. AI: the "Ask K67" model

### 7.1 What it does
- **Explain this:** on any resource, event, or log selection —
  what it is, why it is in this state, the likely causes ranked,
  and the next three checks, citing the exact fields/events it used.
- **Diagnose:** guided triage for the common failures: CrashLoopBackOff,
  ImagePullBackOff, Pending (scheduling), OOMKilled, probe failures,
  Service with no endpoints. Output is a hypothesis list, not a verdict.
- **Draft a fix:** a YAML patch or kubectl command shown as a diff;
  applying it goes through the same preview-and-confirm path as
  any manual action (section 4.3). AI output is never applied directly.
- **Natural-language filter:** "pods in prod using >500Mi that
  restarted today" → translated to a visible filter/selector the
  user can inspect and edit before it runs.
- **Summarise:** namespace or cluster health summary for a standup:
  what changed, what is broken, what is flapping.

### 7.2 Providers
Bring-your-own, configured in `~/.k67/config.yaml`:
OpenAI, Anthropic, and any OpenAI-compatible endpoint, plus
Ollama for fully local models. No K67-operated AI backend in v1:
keys stay on the user's machine, requests go directly to the
provider the user chose. Model is selectable per session; the
footer shows provider, model, and session token spend.

### 7.3 Redaction and privacy (hard rules)
- Secrets values, ConfigMap values flagged sensitive, environment
  variable values, and bearer tokens are never sent to a provider.
  The redactor runs locally before any request and its output is
  viewable: "Show me exactly what you are about to send" is one
  keypress (`A` in the AI panel) and is on by default the first
  time each new context type is sent.
- Log lines are truncated and scrubbed with pattern rules
  (emails, IPs optional, key=value secret shapes) before sending.
- AI is **off** until a provider is configured. A per-cluster
  `.k67-policy.yaml` (or config flag) can disable AI entirely,
  and K67 honours it silently and completely.
- No telemetry, no analytics, no crash reporting with cluster data
  in v1. Session AI history is local-only and wipeable (`:ai-clear`).

### 7.4 Safety model (non-negotiable)
1. Read-only by default. The AI can read cluster state through
   K67's own RBAC-bound client and nothing else.
2. The AI proposes; K67's deterministic code disposes. Any action
   is executed by K67's normal action path after user confirmation,
   never by the model calling tools directly in MVP. (Tool-calling
   agents are explicitly a later, separately specced phase.)
3. Every AI answer that references cluster state must ground in
   data K67 actually fetched in this session; the panel shows its
   sources (resource, field, event) under the answer.
4. Prompt-injection defence: log lines, annotations, and resource
   names are data, never instructions. System prompts state this,
   and any AI-suggested action still passes the human preview.
5. RBAC is the ceiling: K67 can only ever do what the user's
   kubeconfig identity can do, and says so when a fix needs more.

## 8. Technical architecture

### 8.1 Stack
- **Language: Go** (single static binary, fast startup, Navid's
  cluster tooling experience, first-class Kubernetes client).
- **Kubernetes:** `client-go` informers/watches, kubeconfig
  loading identical to kubectl semantics (multi-context, exec
  auth, cloud auth plugins via kubectl credential plugins).
- **TUI:** Bubble Tea (Elm-model event loop) + Lip Gloss (styles)
  + Bubbles (tables, viewports, spinners). Chosen over tview for
  the styling control the cute design system needs.
- **AI layer:** a provider interface (`Explain`, `Diagnose`,
  `DraftFix`, `Filter`) with OpenAI / Anthropic / Ollama
  implementations; streaming responses into the AI panel.
- **Config:** `~/.k67/config.yaml` (themes, keybindings, provider,
  redaction toggles) + per-cluster policy file (section 7.3).
  Config is validated on load with plain-language errors.

### 8.2 Performance and correctness targets
- Startup to interactive on a 500-pod cluster: under 2 seconds
  on a laptop; lists render from cache while watches catch up.
- Memory: informer cache only for views the user has opened in
  MVP (no whole-cluster preload), target under 150 MB typical.
- Degraded mode: if the API server is slow or a watch drops, K67
  shows stale data with a visible "stale" badge rather than
  freezing or blanking.
- Works at 80x24 minimum; mascot and footer collapse gracefully.

### 8.3 Distribution
- GitHub Releases with binaries for macOS (arm64/amd64), Linux
  (arm64/amd64), and Windows (amd64, Windows Terminal recommended).
- Homebrew tap and a container image later; install docs lead
  with `go install` for Go users. Apache-2.0 licence (decision 14.5).

## 9. Testing strategy

- Unit tests for redaction (the critical suite: adversarial
  fixtures — secrets hidden in logs, annotations, env dumps —
  must never survive the redactor), filter translation, and
  action preview generation.
- Fake-clientset integration tests (`client-go` fake) for every
  view and action, including RBAC-denied responses.
- Golden-file TUI tests for the main screens in each theme,
  including Stern Mode and high-contrast.
- AI tests are contract tests against recorded provider responses;
  no live model calls in CI. Diagnosis quality is checked against
  a small fixture set of broken manifests (crash loop, bad image,
  unschedulable) in a kind cluster in CI.
- Property-based testing opportunity (Navid's speciality, optional
  for MVP): fuzz the redactor and the natural-language filter
  translator; any secret-shaped string that leaks is a release blocker.

## 10. Scope

### MVP (v0.1 — the prototype worth building)
- Context/namespace switching, Pods / Deployments / Services /
  Nodes / Events views, describe, YAML (read-only), logs with
  previous-container support
- Actions via preview-and-confirm: restart Deployment, delete Pod,
  scale Deployment, cordon/uncordon Node; exec and port-forward
- Mascot with 5 states, Cat Café + Stern Mode + high-contrast
  themes, `no_cute` config
- Ask K67: Explain + Diagnose for the 6 common failures in 7.1,
  with OpenAI and Ollama providers, full redaction + show-what-is-sent
- Natural-language filter (Pods view only in MVP)
- Config file, per-cluster AI policy file, `:ai-clear`

### Phase 2
- Anthropic provider, Draft-a-fix with diff apply, cluster/namespace
  health summaries
- ConfigMaps/Secrets browsing (values gated), Jobs/CronJobs,
  Ingresses, StatefulSets, DaemonSets, PVCs/StorageClasses
- Helm release view (read-only), custom resources via discovery
- Multi-pod log aggregation, saved filters, plugins (external
  commands like K9s plugins, with a permission prompt)

### Explicitly out of scope (v1)
- AI tool-calling / autonomous remediation of any kind
- Creating resources from scratch or a YAML editor
- Cluster provisioning, upgrades, or node management beyond cordon
- A web UI, a hosted service, accounts, or any K67 cloud
- Multi-cluster fleet management dashboards

## 11. Risks

| Risk | Severity | Mitigation |
| --- | --- | --- |
| AI sends something sensitive to a provider | High | Local redactor with adversarial tests (section 9), show-what-is-sent, Secrets values never in scope, per-cluster AI kill switch |
| User trusts a wrong AI diagnosis | High | Hypotheses not verdicts, grounded sources shown, next checks are read-only, fixes need preview + confirm |
| Prompt injection via logs/annotations | Medium | Data-never-instructions prompting, no direct tool execution by the model in MVP, human preview on all actions |
| Cute tone annoys professionals or reads unserious | Medium | Stern Mode, `no_cute`, jokes banned from errors/confirmations (section 6) |
| K9s comparisons / "clone" accusations | Medium | Original code and branding, positioning stated in README, Apache-2.0, no K9s assets |
| Scope creep into a dashboard platform | Medium | Out-of-scope list (section 10) is part of the spec; new surfaces need a spec amendment |
| Provider costs surprise the user | Low | Session token counter in footer, per-request size caps, local Ollama option |

## 12. Success criteria for MVP

- A user can go from launch to "why is this pod crashing?" —
  pod list, logs, and a grounded AI explanation — in under
  60 seconds on a kind cluster, with no kubectl commands typed.
- Redactor test suite passes with zero leaks across the fixture corpus.
- Every mutating action in the app passes through preview-and-confirm;
  there is no code path around it (checked by test, not by intention).
- K67 remains fully functional, minus AI features, with no provider
  configured and no network beyond the cluster.

## 13. Open questions for the build phase (not blockers for the spec)

- Mascot final art and name for the cat (working name: "Six-Seven").
- Whether exec shell ships in MVP or slips to early Phase 2 if
  Windows terminal handling eats time.
- Exact token/cost display: tokens only, or estimated cost per provider.

## 14. Decisions needed from Navid

1. **AI provider order:** OpenAI + Ollama in MVP (spec default),
   or Anthropic in the first cut instead of one of them.
2. **Repo and licence:** public repo `Sun-Wukhan/k67`, Apache-2.0
   (spec default), or private until MVP is dogfooded.
3. **Mascot:** ASCII cat (spec default, renders everywhere) or
   a Nerd Font / emoji variant with ASCII fallback.
4. **Tone level:** default Cat Café with Stern Mode available
   (spec default), or default to Stern and make cute opt-in.
5. **Exec in MVP:** keep exec in MVP (spec default) or cut it to
   ship the read + diagnose core sooner.
6. **Build go/no-go:** build the MVP in section 10 as the next step,
   or park the spec.

