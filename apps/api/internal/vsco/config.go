package vsco

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
)

//go:embed vsco-config.json
var defaultConfig []byte

// Config maps our names to the studio's VSCO ids. Regenerate vsco-config.json
// when something is renamed or replaced in VSCO.
type Config struct {
	StudioBrandID string            `json:"studioBrandId"`
	LeadSources   map[string]string `json:"leadSources"`
	LeadStatuses  map[string]string `json:"leadStatuses"`
	JobTypes      map[string]string `json:"jobTypes"`
	Workflows     map[string]string `json:"workflows"`
	EventTypes    map[string]string `json:"eventTypes"`
	JobRoles      map[string]string `json:"jobRoles"`
	CustomFields  map[string]string `json:"customFields"`
}

// LoadConfig reads the ids from path, or the built-in file when path is "".
func LoadConfig(path string) (*Config, error) {
	raw := defaultConfig
	if path != "" {
		var err error
		if raw, err = os.ReadFile(path); err != nil {
			return nil, fmt.Errorf("read VSCO config: %w", err)
		}
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse VSCO config: %w", err)
	}
	if c.StudioBrandID == "" {
		return nil, fmt.Errorf("VSCO config: studioBrandId is missing")
	}
	jobTypes := []string{"photo-booth", "videography", "production"}
	for _, need := range []struct {
		name string
		have map[string]string
		keys []string
	}{
		{"leadSources", c.LeadSources, []string{"website-contact", "website-collection-smile", "website-collection-visionary",
			"website-collection-digital-atelier", "website-collection-aurora", "website-collection-resonance", "booth-expo", "other"}},
		{"leadStatuses", c.LeadStatuses, []string{"new", "sent-quote"}},
		{"jobTypes", c.JobTypes, jobTypes},
		{"workflows", c.Workflows, jobTypes},
		{"eventTypes", c.EventTypes, []string{"main-event"}},
		{"jobRoles", c.JobRoles, []string{"partner-a", "partner-b", "planner", "primary-contact", "organizer-client", "venue", "parent-a"}},
		{"customFields", c.CustomFields, []string{"interested-smile", "interested-visionary", "interested-digital-atelier", "interested-aurora",
			"interested-resonance", "reserved-package", "event-setting", "consultation-preference", "builder-submission-link",
			"builder-submission-review", "event-occasion"}},
	} {
		for _, k := range need.keys {
			if need.have[k] == "" {
				return nil, fmt.Errorf("VSCO config: %s.%s is missing", need.name, k)
			}
		}
	}
	return &c, nil
}
