# Literary Lions Forum

A web forum for book enthusiasts implemented as part of studies in Hive Helsinki 2026.

Authors: [Natalia Kim](https://gitea.kood.tech/natkim), [Daniel Fiander](https://gitea.kood.tech/timdanielfiander), [Markus Nieminen](https://gitea.kood.tech/markusnieminen), [Wei Qian](https://gitea.kood.tech/weiqian)

## Features

### Core Features

- **Authentication & User Accounts**:
  - Secure registration with input format validation.
  - Login and session management via [goauth](https://github.com/markusnieminen1/goauth/tree/developing).
- **Posts & Categorization**:
  - Create posts with titles, content, and multi-category tagging.
  - 5 literary discussion categories: _Book_, _Genre_, _In-depth Analysis_, _Character Study_, and _Author Interview_.
- **Comments & Threads**:
  - Authenticated users can participate in discussions by leaving comments on any post and comment.
- **Voting System**:
  - Cast likes (+1) or dislikes (-1) on both posts and comments.
- **Filtering**:
  - Filter by category theme.
  - Filter by user activity scopes: _All posts_, _My created posts_, and _My liked posts_.
- **Dockerization**:
  - Containerized environment orchestrated via Docker Compose.

### Bonus Features

- **Sorting**
- Sort posts by date (Newest / Oldest) or community rating (Highest / Lowest net score).
- **Favorites / Bookmarks**:
  - One-click heart toggle on post to save it to personal bookmarks.
  - Dedicated `My favorites` filter scope to browse all bookmarked posts.
- **User Profiles & Personal Dashboard**:
  - **Public Profile**: View any member's registration date and authored posts.
  - **Owner Dashboard**: When viewing your own profile, access a private management dashboard with an overview of created posts, a preview of saved favorites.
- **Search**:
  - Search interface to quickly find posts by title keywords.
- **Advanced Security**:
  - **Bcrypt Password Hashing**: Passwords encrypted with `bcrypt` (`golang.org/x/crypto/bcrypt`).
  - **UUID Session Tokens**: Secure UUID tokens for session lifecycle management.

## Tech Stack & Architecture

- **Backend**: [Go](https://go.dev/) using the standard library `net/http`.
- **Database**: [SQLite3](https://www.sqlite.org/) via [`mattn/go-sqlite3`](https://github.com/mattn/go-sqlite3) with foreign keys enabled and automated SQL migrations.
- **Authentication**: [`goauth`](https://github.com/markusnieminen1/goauth/tree/developing) for password hashing (bcrypt) and session storage.
- **Frontend**: Server-Side Rendered (SSR) Go `html/template`, responsive CSS, and accessible vanilla JavaScript.
- **Containerization**: Multi-stage Alpine Linux Docker image with CGO support and Docker Compose orchestration.

### Layered Architecture

```
cmd/forum/           # Application entrypoint
internal/
├── config/          # Environment configuration
├── database/        # SQLite connection, SQL migrations & ERD
├── handler/         # HTTP handlers, request parsing, view rendering
├── model/           # Core domain structs (Post, User, Comment, Category, Vote)
├── repository/      # SQL queries, transactions, and data access layer
├── server/          # HTTP server, middleware, and route registration
└── service/         # Business logic, input validation, and domain orchestration
ui/
├── static/          # CSS stylesheets, client-side JS, custom fonts, images
└── template/        # HTML gohtml templates
```

## Getting Started

### Prerequisites

- **Go**: Version `1.26` or later.
- **CGO Compiler**: required for SQLite3 compilation.
- **Docker**: for running containerized.

### Running Locally

1. **Clone the repository**:

   ```bash
   git clone https://gitea.kood.tech/natkim/forum.git
   cd forum
   ```

2. **Run the app**:

   ```bash
   make run
   ```

   _Or using `go run` directly:_

   ```bash
   go run ./cmd/forum
   ```

3. Open your browser and navigate to:

   ```
   http://localhost:8080
   ```

### Running with Docker

Run container:

```bash
make docker-run
# Or: docker compose up
```

To build or rebuild the image:

```bash
make docker-build
# Or: docker compose build
```

To stop the container:

```bash
make docker-stop
# Or: docker compose down
```

### Environment Variables

The application can be configured via environment variables or a `.env` file:

| Variable  | Default Value | Description                            |
| :-------- | :------------ | :------------------------------------- |
| `PORT`    | `8080`        | Port for the HTTP server to listen on. |
| `DB_PATH` | `db/forum.db` | Filepath to the SQLite database file.  |

Example overriding the port:

```bash
PORT=3000 make run
# Or: PORT=3000 docker compose up
```
