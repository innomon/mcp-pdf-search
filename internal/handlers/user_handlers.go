package handlers

import (
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/dgraph-io/badger"
	"mcp-pdf-search/internal/database"
	"mcp-pdf-search/internal/embedding"
	"mcp-pdf-search/internal/models"
)

// UserHandler is a handler for user-facing functions.
type UserHandler struct {
	db        *database.DB
	embedding *embedding.Embedding
	chunkSize int
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(db *database.DB, embedding *embedding.Embedding, chunkSize int) *UserHandler {
	return &UserHandler{db: db, embedding: embedding, chunkSize: chunkSize}
}

// AddPDF is the handler for the addPDF service.
func (h *UserHandler) AddPDF(w http.ResponseWriter, r *http.Request) {
	var input models.AddPDFInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pdfContent, err := base64.StdEncoding.DecodeString(input.PDF)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	hash := sha256.Sum256(pdfContent)
	hashStr := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(hash[:])

	_, err = h.db.Get([]byte("pdf-" + hashStr))
	if err == nil {
		json.NewEncoder(w).Encode(models.AddPDFOutput{Hash: hashStr})
		return
	}
	if err != badger.ErrKeyNotFound {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Store the PDF content.
	if err := h.db.Set([]byte("pdf-"+hashStr), pdfContent); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Extract text from the PDF.
	text, err := extractText(pdfContent)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Store the extracted text.
	if err := h.db.Set([]byte("text-"+hashStr), []byte(text)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Chunk the text.
	chunks := chunkText(text, h.chunkSize)

	// Create and store embeddings for each chunk.
	for i, chunk := range chunks {
		embedding, err := h.embedding.CreateEmbedding(chunk)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		embeddingKey := fmt.Sprintf("embedding-%s-%d", hashStr, i)
		embeddingValue, err := json.Marshal(embedding)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := h.db.Set([]byte(embeddingKey), embeddingValue); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	json.NewEncoder(w).Encode(models.AddPDFOutput{Hash: hashStr})
}

// SearchDocs is the handler for the searchDocs service.
func (h *UserHandler) SearchDocs(w http.ResponseWriter, r *http.Request) {
	var input models.SearchDocsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	searchEmbedding, err := h.embedding.CreateEmbedding(input.Text)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var results []models.SearchResult
	err = h.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()

		prefix := []byte("embedding-")
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			key := item.Key()
			err := item.Value(func(val []byte) error {
				var embedding []float32
				if err := json.Unmarshal(val, &embedding); err != nil {
					return err
				}

				similarity := cosineSimilarity(searchEmbedding, embedding)

				parts := strings.Split(string(key), "-")
				hash := parts[1]
				chunkIndex := 0
				fmt.Sscanf(parts[2], "%d", &chunkIndex)

				text, err := h.db.Get([]byte("text-" + hash))
				if err != nil {
					return err
				}
				chunks := chunkText(string(text), h.chunkSize)

				results = append(results, models.SearchResult{
					Hash:       hash,
					ChunkIndex: chunkIndex,
					Similarity: similarity,
					Text:       chunks[chunkIndex],
				})
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	if len(results) > input.MaxMatches {
		results = results[:input.MaxMatches]
	}

	json.NewEncoder(w).Encode(models.SearchDocsOutput{Results: results})
}

// GetPDF is the handler for the getPDF service.
func (h *UserHandler) GetPDF(w http.ResponseWriter, r *http.Request) {
	hash := strings.TrimPrefix(r.URL.Path, "/pdf/")

	pdfContent, err := h.db.Get([]byte("pdf-" + hash))
	if err != nil {
		if err == badger.ErrKeyNotFound {
			http.Error(w, "pdf not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Write(pdfContent)
}
