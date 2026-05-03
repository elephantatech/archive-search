# Archive Search

A self-hosted document search and Q&A service for developers learning programming languages and technical topics. Upload your docs, get AI-powered answers grounded in your personal knowledge base.

## Features

- **Multi-format ingestion** — PDF, Markdown, plain text, EPUB
- **Hierarchical document structure** — Document → Pages → Chunks for rich contextual retrieval
- **AI-powered Q&A** — Google ADK-Go agent with semantic search, page context, and source citations
- **Multiple LLM backends** — Ollama (default, local), Google Gemini, OpenAI, Anthropic Claude
- **Multi-user** — JWT auth, isolated document collections and chat history per user
- **Three interfaces** — REST API, CLI, and web UI (Go templates + HTMX)

## Architecture

```
┌──────────┐  ┌────���──────┐  ┌──────────────────┐
│ REST API │  │    CLI    │  │     Web UI       │
│  (Chi)   │  │  (Cobra)  │  │ (Templates+HTMX) │
└────┬─────┘  └─���───┬─────┘  └────────┬─────────┘
     └───────┬──────┴─────────────────┘
             ▼
   ┌──────────────────────────────────┐
   │         Application Core         │
   │  ADK Agent  │ Embedding Pipeline │
   │  Auth Svc   │ Document Service   │
   └──────────────────���───────────────┘
        │               │
   ┌────┴────┐   ┌──────┴──────┐
   │ SQLite  │   │  ChromaDB   │──▶ Ollama / Cloud LLMs
   └─────────┘   └─────────────┘
```

See `docs/diagrams/` for detailed C4 architecture diagrams (Excalidraw format).

## Quick Start

### Prerequisites

- Go 1.23+
- Docker (for ChromaDB and Ollama)

### Setup

```bash
# Clone
git clone https://github.com/elephantatech/archive-search.git
cd archive-search

# Start ChromaDB and Ollama
docker compose up -d

# Pull required Ollama models
docker exec -it archive-search-ollama-1 ollama pull llama3.1:8b
docker exec -it archive-search-ollama-1 ollama pull nomic-embed-text

# Configure
cp .env.example .env.local
# Edit .env.local with your settings (defaults work for local Ollama)

# Install dependencies and run
make deps
make dev
```

The server starts at `http://localhost:8080`.

### Using the API

```bash
# Register
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","username":"learner","password":"securepass123"}'

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"securepass123"}'

# Use the access_token from login response for authenticated requests
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer <access_token>"
```

### Using the CLI

```bash
make cli
./archive-search-cli auth login
./archive-search-cli docs ingest ./my-go-book.pdf
./archive-search-cli ask "How do Go interfaces work?"
./archive-search-cli chat  # interactive REPL
```

## Configuration

All settings via environment variables with `ARCHIVE_` prefix or `.env.local` file.

| Variable | Default | Description |
|----------|---------|-------------|
| `ARCHIVE_PORT` | 8080 | Server port |
| `ARCHIVE_LLM_BACKEND` | ollama | LLM provider: ollama, gemini, openai, anthropic |
| `ARCHIVE_EMBED_BACKEND` | ollama | Embedding provider: ollama, openai, gemini |
| `ARCHIVE_OLLAMA_BASE_URL` | http://localhost:11434 | Ollama API URL |
| `ARCHIVE_CHROMA_URL` | http://localhost:8000 | ChromaDB URL |

See `.env.example` for all options.

## LLM Backends

| Backend | Setup | Default Model |
|---------|-------|---------------|
| Ollama | `docker compose up -d` + pull models | llama3.1:8b |
| Gemini | Set `ARCHIVE_GEMINI_API_KEY` | gemini-2.5-flash |
| OpenAI | Set `ARCHIVE_OPENAI_API_KEY` | gpt-4o |
| Claude | Set `ARCHIVE_ANTHROPIC_API_KEY` | claude-sonnet-4-20250514 |

## Project Documentation

- [Full Specification](docs/spec.md) — Detailed project spec with data models, API endpoints, and architecture
- [C4 Diagrams](docs/diagrams/) — System, Container, and Component level architecture diagrams (Excalidraw)

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.23+ |
| Web Framework | [Chi](https://github.com/go-chi/chi) |
| Agent Framework | [Google ADK-Go](https://github.com/google/adk-go) |
| Vector DB | [ChromaDB](https://www.trychroma.com/) |
| SQL DB | SQLite ([GORM](https://gorm.io/)) |
| CLI | [Cobra](https://github.com/spf13/cobra) |
| Web UI | Go templates + [HTMX](https://htmx.org/) + [Tailwind CSS](https://tailwindcss.com/) |

## License

Copyright 2024-2026 elephantatech

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
