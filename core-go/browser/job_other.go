//go:build !windows

package browser

// ProcessJob is a no-op on Unix platforms where chromedp manages process groups natively.
type ProcessJob struct{}

// NewProcessJob creates a no-op ProcessJob on non-Windows hosts.
func NewProcessJob() (*ProcessJob, error) {
	return &ProcessJob{}, nil
}

// AssignPID is a no-op on non-Windows hosts.
func (j *ProcessJob) AssignPID(int) error {
	return nil
}

// Close is a no-op on non-Windows hosts.
func (j *ProcessJob) Close() error {
	return nil
}
