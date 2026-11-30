package main

import (
	"fmt"
	"strings"
)

// Diagnosis is the Ask K67 panel content. In v0.1 this is produced
// by a local rule engine (no network, no provider needed). The
// provider interface in ai.go can replace the wording later; the
// grounding (sources, next checks) stays local and deterministic.
type Diagnosis struct {
	Title   string
	Likely  string
	Checks  []string
	Fix     string
	Sources []string
}

func Diagnose(r Row, logs []string) Diagnosis {
	src := []string{"resource status", fmt.Sprintf("restarts: %d", r.Restarts)}
	if len(logs) > 0 {
		src = append(src, fmt.Sprintf("last %d log lines, redacted locally", len(logs)))
	}
	switch {
	case strings.Contains(r.Status, "CrashLoop"):
		likely := "The container starts, errors, and exits, and Kubernetes keeps restarting it."
		for _, l := range logs {
			if strings.Contains(strings.ToLower(l), "not found") || strings.Contains(strings.ToLower(l), "fatal") {
				likely = "The logs point at a missing file or config: the app starts, cannot find what it needs, and exits. Check the ConfigMap keys against the volume mount first."
				break
			}
		}
		return Diagnosis{"Why is this crashing?", likely,
			[]string{"Compare ConfigMap / Secret keys with the volume mount", "Read the previous container's logs (press l, then p)", "Check whether the last deploy changed a key, path, or env var"},
			"Draft fix: correct the mount or key name, shown as a diff before anything is applied.", src}
	case strings.Contains(r.Status, "ImagePull"):
		return Diagnosis{"Why will this not start?", "The image cannot be pulled: a wrong tag, a missing image, or registry credentials. The logs name the exact image that failed.",
			[]string{"Verify the image name and tag exist in the registry", "Check imagePullSecrets on the pod", "Try a manual pull of the same image"},
			"Draft fix: correct the tag or add the pull secret, previewed before applying.", src}
	case r.Status == "Pending":
		return Diagnosis{"Why is this pending?", "No node could take this pod. The usual causes are CPU or memory requests no node can satisfy, taints, or affinity rules.",
			[]string{"Read the FailedScheduling event (view 5)", "Compare the pod's requests with node capacity (view 4)", "Check taints and nodeSelector / affinity"},
			"Draft fix: lower the requests or add capacity. No draft is applied without your confirmation.", src}
	case strings.Contains(r.Status, "OOM"):
		return Diagnosis{"Why was this killed?", "The container exceeded its memory limit and the kernel killed it (OOMKilled). This is a limit problem or a leak, and the restart count tells you how often.",
			[]string{"Compare memory usage trend with the limit", "Check whether the last release raised memory use", "Look for a leak pattern: steady growth, then kill"},
			"Draft fix: raise the memory limit, or fix the leak. K67 will show the diff first.", src}
	case r.Status == "Running" && r.Restarts >= 3:
		return Diagnosis{"Why does this keep restarting?", "It is running now, but it has restarted several times. Something intermittent (a probe, a dependency, a timeout) keeps knocking it over.",
			[]string{"Check probe settings against real start-up time", "Correlate restarts with dependency outages", "Read logs around the restart times"},
			"No fix drafted yet: gather the restart pattern first.", src}
	case r.Status == "Running":
		return Diagnosis{"Is this healthy?", "Yes, by every signal K67 can see: running, ready, and not restarting. The cat is purring.",
			[]string{"Nothing to check. Enjoy it while it lasts."},
			"No fix needed.", src}
	default:
		return Diagnosis{"What is going on here?", fmt.Sprintf("Status is %s. K67 does not have a specific playbook for this state yet, so here is the honest version: read the events and logs, in that order.", r.Status),
			[]string{"Read the events for this resource (view 5)", "Read the logs (press l)", "Describe the resource and check the status block"},
			"No fix drafted for an unrecognised state.", src}
	}
}
