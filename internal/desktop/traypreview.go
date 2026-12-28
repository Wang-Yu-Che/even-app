package desktop

import "strings"

func trayPreview(status CodexStatus) (label, heading string, rows []string) {
	if len(status.Rows) == 0 {
		return "", "眼镜当前无显示", nil
	}

	stateLabel := map[string]string{
		"thinking":    "AI",
		"tool":        "RUN",
		"needs_input": "INPUT",
		"permission":  "INPUT",
		"paused":      "PAUSE",
		"done":        "DONE",
		"error":       "ERROR",
		"failed":      "ERROR",
	}[status.State]
	if stateLabel == "" {
		stateLabel = strings.ToUpper(status.State)
	}
	if stateLabel != "" {
		label = " " + stateLabel
	}
	return label, "眼镜当前显示", append([]string(nil), status.Rows...)
}
