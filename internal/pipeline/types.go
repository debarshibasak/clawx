// Package pipeline defines the data model and execution engine for clawx pipelines.
// A pipeline is a YAML file that chains multiple packages in sequence.
package pipeline

// Step is one package execution within a pipeline.
type Step struct {
	// Package is the package name (optionally with @version) to install and run.
	Package string `yaml:"package"`
	// Name is an optional human-readable label shown in progress output.
	// Falls back to Package if empty.
	Name string `yaml:"name"`
	// Params are pre-supplied parameter values passed to the package (key=value).
	Params map[string]string `yaml:"params"`
	// OnSuccessOnly skips this step (and all subsequent steps) if the previous
	// step exited non-zero.
	OnSuccessOnly bool `yaml:"on_success_only"`
}

// Pipeline is the top-level structure parsed from a pipeline YAML file.
type Pipeline struct {
	// Name is a human-readable identifier for the pipeline.
	Name string `yaml:"name"`
	// Steps are executed in order.
	Steps []Step `yaml:"steps"`
}

// StepResult holds the outcome of a single step execution.
type StepResult struct {
	Step       Step
	ExitCode   int
	DurationMs int64
	Skipped    bool
	Err        error
}
