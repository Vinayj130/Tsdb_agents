package relabel
 
import (
	"fmt"
	"regexp"
	"strings"
)
 
// MetricSample represents a time series data point
type MetricSample struct {
	Metric    map[string]string `json:"metric"`
	Value     float64           `json:"value"`
	Timestamp int64             `json:"timestamp"`
}
 
// RelabelAction defines the type of relabeling action
type RelabelAction string
 
const (
	ActionReplace     RelabelAction = "replace"
	ActionKeep        RelabelAction = "keep"
	ActionDrop        RelabelAction = "drop"
	ActionHashMod     RelabelAction = "hashmod"
	ActionLabelMap    RelabelAction = "labelmap"
	ActionLabelDrop   RelabelAction = "labeldrop"
	ActionLabelKeep   RelabelAction = "labelkeep"
	ActionUppercase   RelabelAction = "uppercase"
	ActionLowercase   RelabelAction = "lowercase"
)
 
// RelabelConfig defines a single relabeling rule
type RelabelConfig struct {
	SourceLabels []string      `json:"source_labels"`
	Separator    string        `json:"separator"`
	TargetLabel  string        `json:"target_label"`
	Regex        string        `json:"regex"`
	Modulus      uint64        `json:"modulus"`
	Replacement  string        `json:"replacement"`
	Action       RelabelAction `json:"action"`
	// Compiled regex for performance
	compiledRegex *regexp.Regexp `json:"-"`
}
 
// Relabeler provides metric relabeling capabilities
type Relabeler struct {
	configs []RelabelConfig
}
 
// NewRelabeler creates a new relabeler instance
func NewRelabeler(configs []RelabelConfig) (*Relabeler, error) {
	// Compile regex patterns and set defaults
	for i, config := range configs {
		// Set default values
		if config.Separator == "" {
			configs[i].Separator = ";"
		}
		if config.Regex == "" {
			configs[i].Regex = "(.*)"
		}
		if config.Replacement == "" {
			configs[i].Replacement = "$1"
		}
		// Compile regex
		regex, err := regexp.Compile(configs[i].Regex)
		if err != nil {
			return nil, fmt.Errorf("invalid regex in relabel config %d: %v", i, err)
		}
		configs[i].compiledRegex = regex
	}
	return &Relabeler{configs: configs}, nil
}
 
// Apply applies all relabeling rules to a metric sample
func (r *Relabeler) Apply(sample *MetricSample) (*MetricSample, bool) {
	if sample == nil {
		return nil, false
	}
	// Create a copy of the metric labels
	result := &MetricSample{
		Metric:    make(map[string]string),
		Value:     sample.Value,
		Timestamp: sample.Timestamp,
	}
	for k, v := range sample.Metric {
		result.Metric[k] = v
	}
	// Apply each relabeling rule
	for _, config := range r.configs {
		keep := r.applyRule(config, result)
		if !keep {
			return nil, false
		}
	}
	return result, true
}
	for k, v:= range sample.Metric {
		result.Metric[k] = v
	}
// ApplyBatch applies relabeling rules to multiple samples
func (r *Relabeler) ApplyBatch(samples []*MetricSample) []*MetricSample {
	var results []*MetricSample
	for _, sample := range samples {
		if relabeled, keep := r.Apply(sample); keep {
			results = append(results, relabeled)
		}
	}
	return results
}
 
// applyRule applies a single relabeling rule
func (r *Relabeler) applyRule(config RelabelConfig, sample *MetricSample) bool {
	switch config.Action {
	case ActionReplace:
		return r.actionReplace(config, sample)
	case ActionKeep:
		return r.actionKeep(config, sample)
	case ActionDrop:
		return r.actionDrop(config, sample)
	case ActionHashMod:
		return r.actionHashMod(config, sample)
	case ActionLabelMap:
		return r.actionLabelMap(config, sample)
	case ActionLabelDrop:
		return r.actionLabelDrop(config, sample)
	case ActionLabelKeep:
		return r.actionLabelKeep(config, sample)
	case ActionUppercase:
		return r.actionUppercase(config, sample)
	case ActionLowercase:
		return r.actionLowercase(config, sample)
	default:
		return true
	}
}
 
// actionReplace performs replace action
func (r *Relabeler) actionReplace(config RelabelConfig, sample *MetricSample) bool {
	sourceValue := r.getSourceValue(config, sample)
	if config.compiledRegex.MatchString(sourceValue) {
		replacement := config.compiledRegex.ReplaceAllString(sourceValue, config.Replacement)
		if config.TargetLabel != "" {
			sample.Metric[config.TargetLabel] = replacement
		}
	}
	return true
}

// actionKeep performs keep action
func (r *Relabeler) actionKeep(config RelabelConfig, sample *MetricSample) bool {
	sourceValue := r.getSourceValue(config, sample)
	return config.compiledRegex.MatchString(sourceValue)
}
 
// actionDrop performs drop action
func (r *Relabeler) actionDrop(config RelabelConfig, sample *MetricSample) bool {
	sourceValue := r.getSourceValue(config, sample)
	return !config.compiledRegex.MatchString(sourceValue)
}

 
// actionHashMod performs hashmod action
func (r *Relabeler) actionHashMod(config RelabelConfig, sample *MetricSample) bool {
	sourceValue := r.getSourceValue(config, sample)
	if config.Modulus > 0 {
		hash := r.hash(sourceValue) % config.Modulus
		if config.TargetLabel != "" {
			sample.Metric[config.TargetLabel] = fmt.Sprintf("%d", hash)
		}
	}
	return true
}

// actionLabelMap performs labelmap action
func (r *Relabeler) actionLabelMap(config RelabelConfig, sample *MetricSample) bool {
	for labelName, labelValue := range sample.Metric {
		if config.compiledRegex.MatchString(labelName) {
			newLabel := config.compiledRegex.ReplaceAllString(labelName, config.Replacement)
			sample.Metric[newLabel] = labelValue
		}
	}
	return true
}
 
// actionLabelDrop performs labeldrop action
func (r *Relabeler) actionLabelDrop(config RelabelConfig, sample *MetricSample) bool {
	for labelName := range sample.Metric {
		if config.compiledRegex.MatchString(labelName) {
			delete(sample.Metric, labelName)
		}
	}
	return true
}
 
// actionLabelKeep performs labelkeep action
func (r *Relabeler) actionLabelKeep(config RelabelConfig, sample *MetricSample) bool {
	for labelName := range sample.Metric {
		if !config.compiledRegex.MatchString(labelName) {
			delete(sample.Metric, labelName)
		}
	}
	return true
}
 
// actionUppercase performs uppercase action
func (r *Relabeler) actionUppercase(config RelabelConfig, sample *MetricSample) bool {
	sourceValue := r.getSourceValue(config, sample)
	if config.TargetLabel != "" {
		sample.Metric[config.TargetLabel] = strings.ToUpper(sourceValue)
	} else if len(config.SourceLabels) == 1 {
		sample.Metric[config.SourceLabels[0]] = strings.ToUpper(sourceValue)
	}
	return true
}
 
// actionLowercase performs lowercase action
func (r *Relabeler) actionLowercase(config RelabelConfig, sample *MetricSample) bool {
	sourceValue := r.getSourceValue(config, sample)
	if config.TargetLabel != "" {
		sample.Metric[config.TargetLabel] = strings.ToLower(sourceValue)
	} else if len(config.SourceLabels) == 1 {
		sample.Metric[config.SourceLabels[0]] = strings.ToLower(sourceValue)
	}
	return true
}
 
// getSourceValue constructs the source value from source labels
func (r *Relabeler) getSourceValue(config RelabelConfig, sample *MetricSample) string {
	if len(config.SourceLabels) == 0 {
		return ""
	}
	var values []string
	for _, label := range config.SourceLabels {
		if value, exists := sample.Metric[label]; exists {
			values = append(values, value)
		} else {
			values = append(values, "")
		}
	}
	return strings.Join(values, config.Separator)
}
 
// hash performs a simple hash function for hashmod
func (r *Relabeler) hash(s string) uint64 {
	h := uint64(0)
	for _, c := range s {
		h = h*31 + uint64(c)
	}
	return h
}
 
// AddConfig adds a new relabeling configuration
func (r *Relabeler) AddConfig(config RelabelConfig) error {
	// Set defaults
	if config.Separator == "" {
		config.Separator = ";"
	}
	if config.Regex == "" {
		config.Regex = "(.*)"
	}
	if config.Replacement == "" {
		config.Replacement = "$1"
	}
	// Compile regex
	regex, err := regexp.Compile(config.Regex)
	if err != nil {
		return fmt.Errorf("invalid regex: %v", err)
	}
	config.compiledRegex = regex
	r.configs = append(r.configs, config)
	return nil
}
 
// GetConfigs returns all relabeling configurations
func (r *Relabeler) GetConfigs() []RelabelConfig {
	return r.configs
}
 
// PresetRelabelConfigs provides common relabeling configurations
type PresetRelabelConfigs struct{}
 
// NewPresetRelabelConfigs creates preset relabel configurations
func NewPresetRelabelConfigs() *PresetRelabelConfigs {
	return &PresetRelabelConfigs{}
}
 
// KubernetesRelabelConfigs returns common Kubernetes relabeling rules
func (p *PresetRelabelConfigs) KubernetesRelabelConfigs() []RelabelConfig {
	return []RelabelConfig{
		{
			SourceLabels: []string{"__meta_kubernetes_node_name"},
			TargetLabel:  "kubernetes_node",
			Action:       ActionReplace,
		},
		{
			SourceLabels: []string{"__meta_kubernetes_namespace"},
			TargetLabel:  "kubernetes_namespace",
			Action:       ActionReplace,
		},
		{
			SourceLabels: []string{"__meta_kubernetes_pod_name"},
			TargetLabel:  "kubernetes_pod_name",
			Action:       ActionReplace,
		},
		{
			Regex:  "__meta_kubernetes_pod_label_(.+)",
			Action: ActionLabelMap,
		},
	}
}
 
// CleanupRelabelConfigs returns rules to clean up unwanted labels
func (p *PresetRelabelConfigs) CleanupRelabelConfigs() []RelabelConfig {
	return []RelabelConfig{
		{
			Regex:  "__.*",
			Action: ActionLabelDrop,
		},
		{
			SourceLabels: []string{"job"},
			TargetLabel:  "job",
			Regex:        "^$",
			Replacement:  "unknown",
			Action:       ActionReplace,
		},
	}
}
 
// Stats returns relabeler statistics
type RelabelStats struct {
	TotalConfigs     int   `json:"total_configs"`
	ProcessedSamples int64 `json:"processed_samples"`
	DroppedSamples   int64 `json:"dropped_samples"`
}
 
func (r *Relabeler) Stats() RelabelStats {
	return RelabelStats{
		TotalConfigs: len(r.configs),
	}
}
