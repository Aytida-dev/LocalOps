package lab

import (
	"slices"
	"strings"
)

var Groups = []string{
	"Backend", "Containers & Kubernetes", "Databases", "Files & Storage", "Linux Processes",
	"Logs & Monitoring", "Networking", "Security", "Shell & Data",
}

// A generated exercise may combine several comma-separated topics.
func Categories(topic string) []string {
	var groups []string
	for part := range strings.SplitSeq(topic, ",") {
		var name string
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "processes", "process management", "file descriptors", "linux namespaces":
			name = "Linux Processes"
		case "postgresql", "service connectivity":
			name = "Databases"
		case "http", "nginx", "gunicorn", "java", "configuration":
			name = "Backend"
		case "dns", "routing", "http diagnostics", "ports":
			name = "Networking"
		case "entrypoint", "kubernetes service", "pod configuration":
			name = "Containers & Kubernetes"
		case "tls certificates", "openssh", "http hardening":
			name = "Security"
		case "disk usage", "archive recovery", "filesystem", "linux basics", "permissions", "symbolic links", "symlinks":
			name = "Files & Storage"
		case "access logs", "event logs", "log analysis", "logs":
			name = "Logs & Monitoring"
		case "shell puzzle", "json processing", "text encoding", "shell arithmetic", "csv":
			name = "Shell & Data"
		default:
			name = "Other"
		}
		if !slices.Contains(groups, name) {
			groups = append(groups, name)
		}
	}
	return groups
}
