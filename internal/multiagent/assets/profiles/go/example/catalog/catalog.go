package catalog

import "fmt"

type Service struct{}

func (Service) Summarize(name string, checkpointCount int) string {
	return fmt.Sprintf("%s requires %d checkpoints", name, checkpointCount)
}
