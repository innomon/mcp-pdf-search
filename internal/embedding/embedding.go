package embedding

// Embedding is a wrapper around the llama.cpp model.
type Embedding struct {
}

// New creates a new Embedding instance.
func New(modelPath string) (*Embedding, error) {
	return &Embedding{}, nil
}

// CreateEmbedding creates an embedding for the given text.
func (e *Embedding) CreateEmbedding(text string) ([]float32, error) {
	return []float32{}, nil
}

// Close closes the model.
func (e *Embedding) Close() {
}