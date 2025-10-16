# MCP PDF Search Server Specification

This document outlines the technical specification for the MCP PDF Search Server.

## 1. Architecture

The server is a standalone Go application with zero external runtime dependencies. It provides a RESTful API for PDF document ingestion, text extraction, and semantic search.

### 1.1. Core Components

*   **Server Framework**: The server is built using the standard Go `net/http` library, providing a robust and lightweight HTTP server.
*   **Authentication**: API endpoints are secured using ECDSA JWT authentication. A middleware component validates tokens from the `Authorization` header.
*   **Database**: [BadgerDB](https://github.com/dgraph-io/badger) is used as an embedded key-value store for all persistent data, including PDF files, extracted text, and embedding vectors.
*   **PDF Parsing**: Text is extracted from PDF documents using the `rsc.io/pdf` library.
*   **Text Embeddings**: The system is designed to use an embedded `llama.cpp` model for generating text embeddings. Currently, this component is stubbed out to allow the core application to build and run without the CGO dependency being fully resolved.

### 1.2. Directory Structure

```
/
├── cmd/mcp-pdf-search/main.go  # Main application entry point
├── internal/
│   ├── auth/                   # Authentication (JWT, middleware)
│   ├── config/                 # Configuration loading
│   ├── database/               # BadgerDB wrapper
│   ├── embedding/              # Embedding model wrapper (stubbed)
│   ├── handlers/               # HTTP handlers for user and admin functions
│   └── models/                 # Data models for API requests/responses
│   └── server/                 # HTTP server setup and routing
├── go.mod                      # Go module definition
└── spec.md                     # This specification document
```

## 2. API Endpoints

All endpoints expect and return JSON, unless otherwise specified.

### 2.1. User Functions

These endpoints are protected by the JWT authentication middleware.

#### `POST /pdf`

Uploads a new PDF document for processing and storage.

*   **Request Body**: `models.AddPDFInput`
    ```json
    {
      "pdf": "<base64-encoded-pdf-content>"
    }
    ```
*   **Response Body**: `models.AddPDFOutput`
    ```json
    {
      "hash": "<base32-encoded-sha256-hash>"
    }
    ```
*   **Details**: The server calculates the SHA-256 hash of the PDF. If the hash already exists, it returns the existing hash. Otherwise, it saves the PDF, extracts its text, chunks the text, generates embeddings for each chunk, and stores everything in the database.

#### `POST /search`

Searches the stored documents for a given text query.

*   **Request Body**: `models.SearchDocsInput`
    ```json
    {
      "text": "text to search for",
      "maxMatches": 10
    }
    ```
*   **Response Body**: `models.SearchDocsOutput`
    ```json
    {
      "results": [
        {
          "hash": "<pdf-hash>",
          "chunkIndex": 0,
          "similarity": 0.89,
          "text": "the matching text chunk..."
        }
      ]
    }
    ```
*   **Details**: The server generates an embedding for the search text and finds the most similar text chunks in the database using cosine similarity.

#### `GET /pdf/{hash}`

Retrieves a stored PDF document by its hash.

*   **URL Parameter**:
    *   `hash`: The Base32-encoded SHA-256 hash of the PDF.
*   **Response**: The raw PDF file content with a `Content-Type` of `application/pdf`.

### 2.2. Admin Functions (Placeholders)

These endpoints are placeholders and require an "admin" role in the JWT claims.

*   `POST /admin/blacklist`
*   `POST /admin/reset-quota`
*   `POST /admin/usage`
*   `GET /admin/users`

## 3. Build Instructions

### 3.1. Prerequisites

*   Go (version 1.24 or later)
*   A C/C++ compiler toolchain (e.g., GCC)
*   Git

### 3.2. Building the Server

1.  **Clone the repository:**
    ```bash
    git clone <repository-url>
    cd mcp-pdf-search
    ```

2.  **Download Go dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Build the application:**
    ```bash
    go build -o mcp-pdf-search cmd/mcp-pdf-search/main.go
    ```
    This will create an executable file named `mcp-pdf-search` in the project root.

### 3.3. Note on Embeddings (CGO)

The embedding functionality was originally intended to use a CGO wrapper around `llama.cpp`. This introduced complex build dependencies that have been temporarily stubbed out to provide a stable, buildable application core.

To re-enable the CGO-based embeddings in the future, the following steps would be required:

1.  **Clone `llama.cpp`:**
    ```bash
    git clone https://github.com/ggerganov/llama.cpp.git ../llama.cpp
    ```

2.  **Build `llama.cpp`:**
    ```bash
    cd ../llama.cpp
    mkdir build
    cd build
    cmake ..
    cmake --build . --config Release
    ```

3.  **Update the `internal/embedding` package** to use a CGO `llama.cpp` wrapper and uncomment the related code.

4.  **Build the Go application with CGO enabled:**
    ```bash
    export CGO_CXXFLAGS="-I../llama.cpp"
    export CGO_LDFLAGS="-L../llama.cpp/build"
    go build -o mcp-pdf-search cmd/mcp-pdf-search/main.go
    ```
