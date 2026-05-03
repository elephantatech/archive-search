# Archive Search — Project Specification

## 1. Overview

Archive Search is a self-hosted document search and Q&A service designed for developers learning programming languages and technical topics. Users ingest documents (PDF, Markdown, TXT, EPUB) into a personal knowledge base. The service creates embeddings with hierarchical structure (Document → Pages → Chunks) in ChromaDB, then uses a Google ADK-Go powered AI agent to answer questions grounded in those documents.

### 1.1 Goals

- **Directed learning**: Get precise, source-cited answers from your own technical documentation
- **Multi-format ingestion**: Support PDF, Markdown, plain text, and EPUB files
- **Hierarchical retrieval**: Leverage document structure (pages, sections) for richer context in search results
- **Multi-provider LLM**: Default to local Ollama, with options for Gemini, Claude, and OpenAI
- **Multi-user**: Isolated document collections and chat history per user
- **Three interfaces**: REST API, CLI, and web UI

### 1.2 Non-Goals

- Real-time collaborative editing of documents
- OCR or image-based document processing (text extraction only)
- Fine-tuning or training custom models
- Multi-tenant SaaS deployment (designed for self-hosted / small team use)

---

## 2. Architecture

### 2.1 Tech Stack

| Layer | Technology | Rationale |
|-------|-----------|-----------|
| Language | Go 1.23+ | Learning goal + performance |
| Web Framework | Chi | Lightweight, idiomatic, stdlib-compatible |
| Agent Framework | Google ADK-Go | Go-native agent framework with tool calling |
| Vector Database | ChromaDB | Simple, embeddable, good Python/REST API |
| SQL Database | SQLite (GORM) | Zero-config, swappable to PostgreSQL |
| CLI Framework | Cobra | Standard Go CLI toolkit |
| Web UI | Go templates + HTMX + Tailwind CSS | Server-rendered, no JS build step |
| Auth | JWT + bcrypt | Stateless, simple |
| Config | Viper | Env files + env vars + defaults |

### 2.2 C4 Model

See `docs/diagrams/` for Excalidraw diagrams:

- **c4-system.excalidraw** — System Context: Archive Search and its external dependencies
- **c4-container.excalidraw** — Container: Internal services and data stores
- **c4-component.excalidraw** — Component: Modules within the Go application

### 2.3 System Context (C4 Level 1)

```
┌─────────┐         ┌──────────────────┐        ┌─────────────┐
│  User   │────────▶│  Archive Search  │───────▶│   Ollama    │
│(Learner)│         │     System       │        │ (Local LLM) │
└─────────┘         └──────────────────┘        └─────────────┘
                           │    │
                    ┌──────┘    └──────┐
                    ▼                  ▼
             ┌────────────┐    ┌──────────────┐
             │  ChromaDB  │    │ Cloud LLM    │
             │(Vectors)   │    │ APIs         │
             └────────────┘    │(Gemini,      │
                               │ Claude,      │
                               │ OpenAI)      │
                               └──────────────┘
```

### 2.4 Container View (C4 Level 2)

```
┌─────────────────────────────────────────────────────┐
│                  Archive Search                      │
│                                                      │
│  ┌──────────┐  ┌───────────┐  ┌──────────────────┐ │
│  │ REST API │  │    CLI    │  │     Web UI       │ │
│  │ (Chi)    │  │  (Cobra)  │  │ (Templates+HTMX) │ │
│  └────┬─────┘  └─────┬─────┘  └────────┬─────────┘ │
│       │               │                 │            │
│       └───────┬───────┴─────────────────┘            │
│               ▼                                      │
│  ┌─────────────────────────────────────────────┐    │
│  │            Application Core                  │    │
│  │  ┌──────────────┐  ┌─────────────────────┐  │    │
│  │  │  ADK Agent   │  │ Embedding Pipeline  │  │    │
│  │  │  (Search/QA) │  │ (Parse→Chunk→Embed) │  │    │
│  │  └──────────────┘  └─────────────────────┘  │    │
│  │  ┌──────────────┐  ┌─────────────────────┐  │    │
│  │  │ Auth Service │  │ Document Service    │  │    │
│  │  └──────────────┘  └─────────────────────┘  │    │
│  └─────────────────────────────────────────────┘    │
│               │                    │                 │
│       ┌───────┴────────┐    ┌──────┴───────┐        │
│       ▼                ▼    ▼              ▼        │
│  ┌─────────┐   ┌───────────────┐   ┌───────────┐   │
│  │ SQLite  │   │   ChromaDB    │   │  Ollama / │   │
│  │(Users,  │   │  (Embeddings, │   │  Cloud    │   │
│  │ Chat)   │   │   Vectors)    │   │  LLMs     │   │
│  └─────────┘   └───────────────┘   └───────────┘   │
└─────────────────────────────────────────────────────┘
```

---

## 3. Data Model

### 3.1 SQL Schema (SQLite / PostgreSQL)

#### User
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID (text) | Primary key |
| email | text | Unique, not null |
| username | text | Unique, not null |
| hashed_password | text | Not null |
| embed_backend | text | Default: "ollama" |
| embed_model | text | Default: "nomic-embed-text" |
| is_active | boolean | Default: true |
| created_at | timestamp | Auto |
| updated_at | timestamp | Auto |

#### Document
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID (text) | Primary key |
| user_id | UUID (text) | FK → User, indexed |
| filename | text | Not null |
| file_type | text | Not null (pdf, md, txt, epub) |
| file_path | text | Not null |
| file_size | integer | |
| title | text | |
| page_count | integer | |
| chunk_count | integer | |
| status | text | Default: "pending" (pending, processing, ready, error) |
| error_message | text | Nullable |
| created_at | timestamp | Auto |
| updated_at | timestamp | Auto |

#### Page
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID (text) | Primary key |
| document_id | UUID (text) | FK → Document, indexed |
| page_number | integer | Not null |
| char_count | integer | |

#### ChatSession
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID (text) | Primary key |
| user_id | UUID (text) | FK → User, indexed |
| title | text | |
| created_at | timestamp | Auto |
| updated_at | timestamp | Auto |

#### ChatMessage
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID (text) | Primary key |
| session_id | UUID (text) | FK → ChatSession, indexed |
| role | text | Not null (user, assistant) |
| content | text | Not null |
| sources | text | JSON array of SourceRef |
| created_at | timestamp | Auto |

### 3.2 ChromaDB Schema

**Collection strategy**: One collection per user, named `user_{user_id}`

**Embedding function**: Configured per-user (tracked in User.embed_backend / embed_model)

**Chunk record**:
```json
{
  "id": "{doc_id}:p{page_number}:c{chunk_index}",
  "document": "<chunk text>",
  "embedding": [0.12, -0.34, ...],
  "metadata": {
    "document_id": "uuid",
    "document_title": "Learning Go",
    "filename": "learning_go.pdf",
    "file_type": "pdf",
    "page_number": 42,
    "chunk_index": 3,
    "total_chunks_in_page": 7,
    "level": "chunk"
  }
}
```

**Hierarchical retrieval**:
1. Query returns top-N chunks with relevance scores
2. For each top chunk, fetch sibling chunks from same page: `where={"document_id": X, "page_number": Y}`
3. Assemble full page context ordered by chunk_index
4. Pass assembled context to LLM agent

---

## 4. API Specification

Base URL: `http://localhost:8080`

All protected endpoints require: `Authorization: Bearer <access_token>`

### 4.1 Authentication

#### POST /api/auth/register
Create a new user account.

**Request**:
```json
{
  "email": "user@example.com",
  "username": "learner",
  "password": "securepass123"
}
```

**Response** (201):
```json
{
  "user": { "id": "uuid", "email": "...", "username": "..." },
  "tokens": {
    "access_token": "eyJ...",
    "refresh_token": "eyJ...",
    "token_type": "Bearer",
    "expires_in": 1800
  }
}
```

**Errors**: 400 (validation), 409 (email/username taken)

#### POST /api/auth/login
Authenticate and receive tokens.

**Request**:
```json
{
  "email": "user@example.com",
  "password": "securepass123"
}
```

**Response** (200): Same as register

**Errors**: 401 (invalid credentials)

#### POST /api/auth/refresh
Refresh an expired access token.

**Request**:
```json
{ "refresh_token": "eyJ..." }
```

**Response** (200): New TokenPair

#### GET /api/auth/me 🔒
Get current user profile.

**Response** (200): User object

### 4.2 Documents

#### POST /api/documents/upload 🔒
Upload one or more files for ingestion.

**Request**: `multipart/form-data` with `files` field

**Response** (202):
```json
{
  "documents": [
    {
      "id": "uuid",
      "filename": "learning_go.pdf",
      "file_type": "pdf",
      "status": "pending"
    }
  ]
}
```

Ingestion happens asynchronously. Poll status via GET.

#### GET /api/documents 🔒
List user's documents.

**Query params**: `?status=ready&page=1&limit=20`

**Response** (200):
```json
{
  "documents": [...],
  "total": 42,
  "page": 1,
  "limit": 20
}
```

#### GET /api/documents/{id} 🔒
Get document detail including page metadata.

**Response** (200):
```json
{
  "id": "uuid",
  "filename": "learning_go.pdf",
  "title": "Learning Go",
  "file_type": "pdf",
  "page_count": 350,
  "chunk_count": 1200,
  "status": "ready",
  "pages": [
    { "page_number": 1, "char_count": 2400 },
    ...
  ]
}
```

#### DELETE /api/documents/{id} 🔒
Delete document, associated pages, and ChromaDB chunks.

**Response** (204): No content

### 4.3 Search

#### POST /api/search/query 🔒
Semantic search across user's documents.

**Request**:
```json
{
  "query": "how do Go interfaces work",
  "n_results": 10,
  "document_ids": ["uuid1", "uuid2"]
}
```

`document_ids` is optional — omit to search all documents.

**Response** (200):
```json
{
  "results": [
    {
      "document_id": "uuid",
      "document_title": "Learning Go",
      "page_number": 42,
      "chunk_text": "An interface in Go is a type that...",
      "relevance_score": 0.92
    }
  ]
}
```

#### POST /api/search/ask 🔒
Ask a question — routed through the ADK agent for a synthesized answer.

**Request**:
```json
{
  "question": "Explain how Go interfaces differ from Java interfaces",
  "document_ids": ["uuid1"],
  "session_id": "uuid"
}
```

`session_id` is optional — if provided, the conversation context is included.

**Response** (200):
```json
{
  "answer": "In Go, interfaces are implicitly satisfied...",
  "sources": [
    {
      "document_id": "uuid",
      "document_title": "Learning Go",
      "page_number": 42,
      "chunk_text": "...",
      "relevance_score": 0.92
    }
  ],
  "session_id": "uuid"
}
```

### 4.4 Chat

#### POST /api/chat/sessions 🔒
Create a new chat session.

**Request**:
```json
{ "title": "Go Interfaces" }
```

`title` is optional — auto-generated from first message if omitted.

**Response** (201): ChatSession object

#### GET /api/chat/sessions 🔒
List user's chat sessions, ordered by most recent.

**Response** (200):
```json
{
  "sessions": [
    { "id": "uuid", "title": "Go Interfaces", "created_at": "...", "updated_at": "..." }
  ]
}
```

#### GET /api/chat/sessions/{id} 🔒
Get session with all messages.

**Response** (200): ChatSession with messages array

#### POST /api/chat/sessions/{id}/messages 🔒
Send a message and receive a streamed response via SSE.

**Request**:
```json
{ "content": "What are the different ways to implement interfaces in Go?" }
```

**Response**: `text/event-stream` (SSE)
```
data: {"type":"token","content":"In"}
data: {"type":"token","content":" Go"}
data: {"type":"token","content":","}
...
data: {"type":"sources","sources":[...]}
data: {"type":"done","message_id":"uuid"}
```

#### DELETE /api/chat/sessions/{id} 🔒
Delete a chat session and all its messages.

**Response** (204): No content

---

## 5. Embedding Pipeline

### 5.1 Pipeline Flow

```
File Upload / Watch Folder
        │
        ▼
   ┌─────────┐
   │  Parse   │  Extract text with page boundaries
   └────┬─────┘  PDF: pymupdf/pdftotext per page
        │        MD: split by # headings
        │        TXT: split by paragraphs
        │        EPUB: chapters via OPF manifest
        ▼
   ┌─────────┐
   │  Chunk   │  Recursive character splitting
   └────┬─────┘  Size: ~2000 chars, Overlap: ~200 chars
        │        Respects sentence boundaries
        │        Maintains page_number reference
        ▼
   ┌─────────┐
   │  Embed   │  Generate vector embeddings
   └────┬─────┘  Ollama: nomic-embed-text (default)
        │        OpenAI: text-embedding-3-small
        │        Gemini: embedding-001
        ▼
   ┌─────────┐
   │  Store   │  Insert into ChromaDB
   └────┬─────┘  With hierarchical metadata
        │        Update Document status → "ready"
        ▼
   ┌─────────┐
   │  Index   │  Create Page records in SQL
   └─────────┘  Update page_count, chunk_count
```

### 5.2 Parser Interface

```go
type Parser interface {
    Parse(filePath string) ([]PageContent, error)
    SupportedTypes() []string
}

type PageContent struct {
    PageNumber int
    Text       string
}
```

### 5.3 Chunking Strategy

- **Algorithm**: Recursive character text splitting
- **Chunk size**: 2000 characters (configurable via `ARCHIVE_CHUNK_SIZE`)
- **Overlap**: 200 characters (configurable via `ARCHIVE_CHUNK_OVERLAP`)
- **Separators** (in priority order): `\n\n`, `\n`, `. `, ` `, ``
- **Constraint**: Each chunk retains its source `page_number` for hierarchy

### 5.4 Embedding Model Consistency

Once a user's ChromaDB collection is created with an embedding model, all future additions must use the same model (same vector dimensionality). The user's `embed_backend` and `embed_model` are stored in the User record. Changing the embedding model requires a full re-index of all documents.

---

## 6. ADK-Go Agent

### 6.1 Agent Definition

The agent is created per-request with user-specific tools (closures over the user's ChromaDB collection).

```go
llmagent.Config{
    Name:        "archive_search",
    Description: "AI assistant that answers questions from the user's document library",
    Model:       model,           // from model factory
    Instruction: SystemInstruction,
    Tools:       userTools,       // closure-bound to user's collection
}
```

### 6.2 System Instruction

```
You are Archive Search, an AI research assistant that helps users find and
understand information from their personal document library.

BEHAVIOR:
- When asked a question, ALWAYS use semantic_search first to find relevant content.
- If a search result looks promising but needs more context, use get_page_context.
- Provide directed, specific answers grounded in the documents. Cite your sources.
- If the documents don't contain relevant information, say so clearly.
- When citing, reference the document title and page number.
- Format answers with clear structure: headings, bullet points, code blocks.

IMPORTANT: Never fabricate information. Only answer based on what's in the documents.
```

### 6.3 Agent Tools

| Tool | Purpose | Input | Output |
|------|---------|-------|--------|
| `semantic_search` | Find relevant chunks | query (string), n_results (int) | Ranked chunks with metadata |
| `get_page_context` | Get full page context | document_id (string), page_number (int) | All chunks from page, assembled |
| `list_documents` | Show available docs | (none) | Document titles, types, page counts |

### 6.4 LLM Backend Factory

| Backend | ADK Integration | Model Default |
|---------|----------------|---------------|
| Ollama | Custom `model.LLM` adapter | llama3.1:8b |
| Gemini | Native ADK support | gemini-2.5-flash |
| OpenAI | Custom `model.LLM` adapter | gpt-4o |
| Anthropic | Custom `model.LLM` adapter | claude-sonnet-4-20250514 |

Each adapter implements the single-method interface:
```go
GenerateContent(ctx context.Context, req *LLMRequest, stream bool) iter.Seq2[*LLMResponse, error]
```

---

## 7. Authentication & Authorization

### 7.1 Flow

1. **Register**: email + username + password → bcrypt hash → store User → return JWT pair
2. **Login**: email + password → verify hash → generate access (30min) + refresh (7 days) tokens
3. **Access**: Bearer token in Authorization header → middleware validates → injects userID in context
4. **Refresh**: POST refresh_token → validate → issue new token pair

### 7.2 Data Isolation

- Each user gets their own ChromaDB collection: `user_{user_id}`
- All SQL queries filter by `user_id`
- File uploads stored in `data/uploads/{user_id}/`
- No cross-user data access is possible through the API

---

## 8. User Interfaces

### 8.1 REST API

See Section 4 for full endpoint specification. Built with Chi router, JSON request/response, SSE for streaming.

### 8.2 CLI

```
archive-search serve [--port 8080]            # Start the HTTP server
archive-search auth register                   # Register interactively
archive-search auth login                      # Login interactively
archive-search docs ingest <file_or_dir>       # Ingest documents
archive-search docs list                       # List all documents
archive-search docs delete <id>                # Delete a document
archive-search docs watch                      # Watch folder for new files
archive-search search "query"                  # Quick semantic search
archive-search ask "question"                  # One-shot Q&A
archive-search chat [--session <id>]           # Interactive chat REPL
archive-search config show                     # Show current config
archive-search config set <key> <value>        # Set config value
```

CLI stores auth token in `~/.config/archive_search/token.json`. For local single-user mode, `--local` flag auto-creates a default user.

### 8.3 Web UI

Server-rendered Go templates with HTMX for interactivity and Tailwind CSS for styling.

**Pages**:
- `/` — Login / Register
- `/chat` — Chat interface (main view)
- `/documents` — Document management (upload, list, delete)

**Layout**:
- Left sidebar: Chat session list, "New Chat" button, document library link
- Main area: Chat messages with markdown rendering
- Top bar: Model selector dropdown, user menu

**HTMX Patterns**:
- Chat submit: `hx-post` → append message partial
- Streaming: `hx-ext="sse"` with `sse-connect` for real-time tokens
- Document upload: `hx-post` with `multipart/form-data`
- Session list: `hx-get` with `hx-trigger="load"`

---

## 9. Configuration

All configuration via environment variables with `ARCHIVE_` prefix or `.env.local` file.

| Variable | Default | Description |
|----------|---------|-------------|
| `ARCHIVE_HOST` | 0.0.0.0 | Server bind address |
| `ARCHIVE_PORT` | 8080 | Server port |
| `ARCHIVE_DATABASE_URL` | file:data/archive_search.db | SQLite path or Postgres DSN |
| `ARCHIVE_CHROMA_URL` | http://localhost:8000 | ChromaDB server URL |
| `ARCHIVE_LLM_BACKEND` | ollama | LLM provider (ollama/gemini/openai/anthropic) |
| `ARCHIVE_LLM_MODEL` | (auto) | Override model name |
| `ARCHIVE_EMBED_BACKEND` | ollama | Embedding provider |
| `ARCHIVE_EMBED_MODEL` | nomic-embed-text | Embedding model name |
| `ARCHIVE_OLLAMA_BASE_URL` | http://localhost:11434 | Ollama API URL |
| `ARCHIVE_GEMINI_API_KEY` | | Google AI API key |
| `ARCHIVE_OPENAI_API_KEY` | | OpenAI API key |
| `ARCHIVE_ANTHROPIC_API_KEY` | | Anthropic API key |
| `ARCHIVE_JWT_SECRET` | change-me-in-production | JWT signing secret |
| `ARCHIVE_JWT_ACCESS_EXPIRE_MIN` | 30 | Access token lifetime (minutes) |
| `ARCHIVE_JWT_REFRESH_EXPIRE_DAYS` | 7 | Refresh token lifetime (days) |
| `ARCHIVE_UPLOAD_DIR` | data/uploads | File upload directory |
| `ARCHIVE_WATCH_DIR` | data/watch | Folder watcher directory |
| `ARCHIVE_CHUNK_SIZE` | 2000 | Chunk size in characters |
| `ARCHIVE_CHUNK_OVERLAP` | 200 | Chunk overlap in characters |

---

## 10. Deployment

### 10.1 Local Development

```bash
# Start dependencies
docker compose up -d

# Pull Ollama models
docker exec -it archive_search-ollama-1 ollama pull llama3.1:8b
docker exec -it archive_search-ollama-1 ollama pull nomic-embed-text

# Copy and configure env
cp .env.example .env.local

# Run server
make dev
```

### 10.2 Docker Compose (Full Stack)

A production docker-compose would add the Archive Search service itself:

```yaml
services:
  app:
    build: .
    ports:
      - "8080:8080"
    env_file: .env.local
    depends_on:
      - chromadb
      - ollama
    volumes:
      - ./data:/app/data
  chromadb:
    image: chromadb/chroma:latest
    ports:
      - "8000:8000"
    volumes:
      - chroma_data:/chroma/chroma
  ollama:
    image: ollama/ollama:latest
    ports:
      - "11434:11434"
    volumes:
      - ollama_data:/root/.ollama
```

### 10.3 Database Migration to PostgreSQL

1. Set `ARCHIVE_DATABASE_URL=postgres://user:pass@host:5432/archive_search`
2. Swap GORM driver import from `gorm.io/driver/sqlite` to `gorm.io/driver/postgres`
3. GORM AutoMigrate handles schema creation

---

## 11. Implementation Phases

| Phase | Scope | Verify |
|-------|-------|--------|
| 1. Foundation | Go module, config, GORM models, auth, Chi router | Register/login/me via curl |
| 2. Embedding Pipeline | ChromaDB client, parsers, chunker, embedder, upload endpoint | Upload PDF → chunks in ChromaDB |
| 3. ADK Agent | Model adapters, agent tools, agent definition, search/ask endpoints | Ask question → grounded answer |
| 4. Chat + History | Chat CRUD, persistent sessions, SSE streaming | Multi-turn conversation |
| 5. CLI | Cobra commands, interactive chat REPL, folder watcher | Full CLI workflow |
| 6. Web UI | Templates, HTMX chat, document management | Full browser workflow |
| 7. Additional Backends | OpenAI/Claude/Gemini adapters + embedding support | Switch backends, same behavior |

---

## 12. Project Structure

```
archive_search/
├── cmd/
│   ├── server/main.go           # HTTP server entry point
│   └── cli/main.go              # CLI entry point
├── internal/
│   ├── config/config.go         # Viper configuration
│   ├── models/                  # GORM models (user, document, chat)
│   ├── database/database.go     # DB init + migrations
│   ├── auth/                    # JWT, bcrypt, middleware, service
│   ├── api/                     # Chi router, middleware, handlers
│   ├── agent/                   # ADK-Go agent, tools, model factory
│   ├── embedding/               # Pipeline, parsers, chunker, embedder
│   ├── vectorstore/             # ChromaDB REST client
│   ├── services/                # Business logic layer
│   ├── watcher/                 # Folder watcher (fsnotify)
│   └── web/                     # Templates, static files, handlers
├── docs/
│   ├── spec.md                  # This file
│   └── diagrams/                # Excalidraw C4 diagrams
├── data/                        # Runtime data (gitignored)
├── tests/                       # Test files
├── go.mod / go.sum
├── Makefile
├── docker-compose.yml
├── .env.example
└── .gitignore
```
