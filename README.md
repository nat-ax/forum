# Literary Lions Forum

A web forum for book enthusiasts implemented as part of studies in Hive Helsinki 2026.

Authors: [Natalia Kim](https://gitea.kood.tech/natkim), [Daniel Fiander](https://gitea.kood.tech/timdanielfiander), [Markus Nieminen](https://gitea.kood.tech/markusnieminen), [Wei Qian](https://gitea.kood.tech/weiqian)

## Features

### Authentication & User Accounts

- **Registration**: Account creation with validation.
- **Session Management**: Cookie-based authentication with secure session tokens via [goauth](https://github.com/markusnieminen1/goauth/tree/developing).
- **User Profiles**: Profile pages showcasing user registration info and all authored posts.

### Posts & Categorization

- **Discussion Threads**: Create discussion posts with title, content, and multi-category tagging.
- **Categories**: Discussions under the themes: _Book_, _Genre_, _In-depth Analysis_, _Character Study_, _Author Interview_.

### Comments & Discussions

- **Threaded Replies**: Engage in discussions by leaving comments on any post or comment.

### Voting (Likes, Dislikes)

- **Mutual Exclusivity**: Cast a like (+1) or dislike (-1) on posts and comments. Voting again toggles or changes your reaction.

### Filtering, Sorting & Search

- **Filter by Scope**:
  - **All posts**: Browse the entire community feed.
  - **My created posts**: View posts created by your account.
  - **My liked posts**: Filter posts you have upvoted.
  - **My favorites**: View bookmarked posts.
- **Filter by Category**: Narrow posts down to any specific discussion theme.
- **Sorting**:
  - **Date**: Newest first or Oldest first.
  - **Rating**: Highest net rating or Lowest net rating.
- **Keyword Search**: Search across post titles and authors.

### Bookmarks (Favorites)

- Save any post to your personal favorites.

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
