package config

// PrioritySource wraps any source to add priority.
// It embeds a Source and adds a priority field.
type PrioritySource struct {
	Source
	priority int
}

// Priority returns the priority of the BaseSource, which is always 0.
func (b BaseSource) Priority() int { return 0 }

// Priority returns the priority of the SourceWrapper.
func (sw SourceWrapper) Priority() int { return sw.priority }

// Priority returns the priority of the PrioritySource.
func (ps *PrioritySource) Priority() int { return ps.priority }
