package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Row is one resource in a view.
type Row struct {
	Name     string
	Ready    string
	Status   string
	Restarts int
	Age      string
	Extra    string // cpu/mem, image, etc.
	Node     string
	Logs     []string
}

type Provider interface {
	Name() string
	Rows(view string) []Row
	LogsFor(r Row) []string
	Scale(deploy string, replicas int) string
	DeletePod(pod string) string
}

// ---- Demo provider: the fake cluster from the mockups ----
type DemoProvider struct{}

func (DemoProvider) Name() string { return "demo cluster (no kubectl context found)" }

var demoPods = []Row{
	{Name: "web-6f8b9c4d7-a1b2c", Ready: "1/1", Status: "Running", Age: "3d", Extra: "42m · 118Mi", Node: "node-1"},
	{Name: "api-7d9f5b6c8-x4k9p", Ready: "0/1", Status: "CrashLoopBackOff", Restarts: 14, Age: "2h", Extra: "3m · 61Mi", Node: "node-2",
		Logs: []string{"starting api server...", "FATAL config file not found:", "/etc/api/config.yaml", "exiting with code 1"}},
	{Name: "api-7d9f5b6c8-m2qwe", Ready: "1/1", Status: "Running", Restarts: 1, Age: "2h", Extra: "210m · 342Mi", Node: "node-3"},
	{Name: "worker-5c4d3b2a-z8rty", Ready: "1/1", Status: "Running", Age: "5d", Extra: "480m · 512Mi", Node: "node-1",
		Logs: []string{"INFO job 8841 picked up · queue=emails", "INFO job 8841 done in 0.9s", "WARN smtp timeout after 30s, retry 1/3", "WARN smtp timeout after 30s, retry 2/3", "ERROR job 8842 failed · will requeue in 5m", "INFO job 8843 done in 0.4s"}},
	{Name: "cache-0", Ready: "1/1", Status: "Running", Age: "5d", Extra: "25m · 96Mi", Node: "node-2"},
	{Name: "billing-8a7b6c5d-p9o8i", Ready: "1/1", Status: "Running", Restarts: 3, Age: "1d", Extra: "130m · 780Mi", Node: "node-3"},
	{Name: "scheduler-6e5f4a3b-u7y6t", Ready: "0/1", Status: "Pending", Age: "4m", Extra: "—", Node: "—"},
	{Name: "imgpull-3f2a1b9c-q7w8e", Ready: "0/1", Status: "ImagePullBackOff", Restarts: 2, Age: "18m", Extra: "—", Node: "node-1",
		Logs: []string{"Failed to pull image \"registry.example.com/app:v9.9.9\": not found"}},
	{Name: "oom-9c8b7a6f-d5e4f", Ready: "0/1", Status: "OOMKilled", Restarts: 6, Age: "1h", Extra: "— · 512Mi limit", Node: "node-3",
		Logs: []string{"memory cgroup out of memory: Killed process 412 (app)"}},
}

var demoDeploys = []Row{
	{Name: "api", Ready: "2/3", Status: "Available", Restarts: 3, Age: "44d", Extra: "api:1.42.0", Node: ""},
	{Name: "web", Ready: "3/3", Status: "Available", Age: "44d", Extra: "web:2.9.1", Node: ""},
	{Name: "worker", Ready: "2/2", Status: "Available", Age: "31d", Extra: "worker:0.18.3", Node: ""},
	{Name: "billing", Ready: "1/1", Status: "Available", Age: "12d", Extra: "billing:1.3.0", Node: ""},
}

var demoServices = []Row{
	{Name: "api", Ready: "ClusterIP", Status: "10.0.0.12", Age: "44d", Extra: "8080/TCP", Node: ""},
	{Name: "web", Ready: "LoadBalancer", Status: "10.0.0.20", Age: "44d", Extra: "443/TCP", Node: ""},
	{Name: "cache", Ready: "ClusterIP", Status: "10.0.0.31", Age: "31d", Extra: "6379/TCP", Node: ""},
}

var demoNodes = []Row{
	{Name: "node-1", Ready: "Ready", Status: "Running", Age: "90d", Extra: "v1.31.4", Node: ""},
	{Name: "node-2", Ready: "Ready", Status: "Running", Age: "90d", Extra: "v1.31.4", Node: ""},
	{Name: "node-3", Ready: "Ready", Status: "Running", Age: "90d", Extra: "v1.31.4", Node: ""},
}

var demoEvents = []Row{
	{Name: "BackOff", Ready: "Warning", Status: "pod/api-7d9f5b6c8-x4k9p", Age: "2m", Extra: "Back-off restarting failed container", Node: ""},
	{Name: "FailedScheduling", Ready: "Warning", Status: "pod/scheduler-6e5f4a3b", Age: "4m", Extra: "0/3 nodes available: insufficient cpu", Node: ""},
	{Name: "Pulled", Ready: "Normal", Status: "pod/web-6f8b9c4d7", Age: "3d", Extra: "Image pulled successfully", Node: ""},
}

func (DemoProvider) Rows(view string) []Row {
	switch view {
	case "deployments":
		return demoDeploys
	case "services":
		return demoServices
	case "nodes":
		return demoNodes
	case "events":
		return demoEvents
	default:
		return demoPods
	}
}

func (DemoProvider) LogsFor(r Row) []string {
	if len(r.Logs) > 0 {
		return r.Logs
	}
	return []string{fmt.Sprintf("INFO %s started, all whiskers nominal", r.Name), "INFO health check ok"}
}

func (DemoProvider) Scale(deploy string, replicas int) string {
	return fmt.Sprintf("demo: deployment/%s would be scaled to %d (nothing real was touched, the cat just imagined it)", deploy, replicas)
}

func (DemoProvider) DeletePod(pod string) string {
	return fmt.Sprintf("demo: pod/%s would be deleted (simulated)", pod)
}

// ---- Kubectl provider: real cluster through the user's kubectl ----
type KubectlProvider struct{ NS string }

func (k KubectlProvider) Name() string { return "kubectl · namespace " + k.NS }

type k8sList struct {
	Items []struct {
		Metadata struct {
			Name              string `json:"name"`
			CreationTimestamp string `json:"creationTimestamp"`
		} `json:"metadata"`
		Status struct {
			Phase             string `json:"phase"`
			ContainerStatuses []struct {
				Ready        bool `json:"ready"`
				RestartCount int  `json:"restartCount"`
				State        struct {
					Waiting *struct {
						Reason string `json:"reason"`
					} `json:"waiting"`
				} `json:"state"`
				LastState struct {
					Terminated *struct {
						Reason string `json:"reason"`
					} `json:"terminated"`
				} `json:"lastState"`
			} `json:"containerStatuses"`
		} `json:"status"`
		Spec struct {
			NodeName   string `json:"nodeName"`
			Containers []struct {
				Image string `json:"image"`
			} `json:"containers"`
		} `json:"spec"`
	} `json:"items"`
}

func kubectl(args ...string) (string, error) {
	out, err := exec.Command("kubectl", args...).CombinedOutput()
	return string(out), err
}

func (k KubectlProvider) Rows(view string) []Row {
	kind := map[string]string{"pods": "pods", "deployments": "deployments", "services": "services", "nodes": "nodes", "events": "events"}[view]
	if kind == "" {
		kind = "pods"
	}
	args := []string{"get", kind, "-o", "json"}
	if view != "nodes" {
		args = append(args, "-n", k.NS)
	}
	out, err := kubectl(args...)
	if err != nil {
		return []Row{{Name: "kubectl error", Status: strings.TrimSpace(out)}}
	}
	var list k8sList
	if json.Unmarshal([]byte(out), &list) != nil {
		return nil
	}
	var rows []Row
	for _, it := range list.Items {
		status := it.Status.Phase
		restarts := 0
		ready := 0
		for _, cs := range it.Status.ContainerStatuses {
			restarts += cs.RestartCount
			if cs.Ready {
				ready++
			}
			if cs.State.Waiting != nil && cs.State.Waiting.Reason != "" {
				status = cs.State.Waiting.Reason
			}
			if cs.LastState.Terminated != nil && cs.LastState.Terminated.Reason == "OOMKilled" {
				status = "OOMKilled"
			}
		}
		img := ""
		if len(it.Spec.Containers) > 0 {
			img = it.Spec.Containers[0].Image
		}
		rows = append(rows, Row{
			Name: it.Metadata.Name, Ready: fmt.Sprintf("%d/%d", ready, max(1, len(it.Status.ContainerStatuses))),
			Status: status, Restarts: restarts, Age: it.Metadata.CreationTimestamp, Extra: img, Node: it.Spec.NodeName,
		})
	}
	return rows
}

func (k KubectlProvider) LogsFor(r Row) []string {
	out, err := kubectl("logs", "-n", k.NS, "--tail=50", "--previous", r.Name)
	if err != nil || strings.TrimSpace(out) == "" {
		out, _ = kubectl("logs", "-n", k.NS, "--tail=50", r.Name)
	}
	if strings.TrimSpace(out) == "" {
		return []string{"(no logs)"}
	}
	return strings.Split(strings.TrimRight(out, "\n"), "\n")
}

func (k KubectlProvider) Scale(deploy string, replicas int) string {
	out, err := kubectl("scale", "-n", k.NS, "deployment/"+deploy, fmt.Sprintf("--replicas=%d", replicas))
	if err != nil {
		return "scale failed: " + strings.TrimSpace(out)
	}
	return strings.TrimSpace(out)
}

func (k KubectlProvider) DeletePod(pod string) string {
	out, err := kubectl("delete", "pod", "-n", k.NS, pod)
	if err != nil {
		return "delete failed: " + strings.TrimSpace(out)
	}
	return strings.TrimSpace(out)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// pickProvider: kubectl with a reachable cluster wins, else demo.
func pickProvider(forceDemo bool, ns string) Provider {
	if forceDemo {
		return DemoProvider{}
	}
	if _, err := exec.LookPath("kubectl"); err == nil {
		if _, err := kubectl("cluster-info", "--request-timeout=3s"); err == nil {
			return KubectlProvider{NS: ns}
		}
	}
	return DemoProvider{}
}
