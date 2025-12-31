package worker

// Worker interface for background tasks
type Worker interface {
	Start() error
	Stop() error
}

// NopWorker is a no-op worker
type NopWorker struct{}

// NewNopWorker creates a new NopWorker
func NewNopWorker() Worker {
	return &NopWorker{}
}
func (w *NopWorker) Start() error {
	return nil
}

func (w *NopWorker) Stop() error {
	return nil
}
