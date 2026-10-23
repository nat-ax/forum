# Entity-Relationship Diagram (ERD) - Literary Lions Forum

This document defines the relational database architecture for the Literary Lions Forum.

## 1. Visual Entity-Relationship Diagram

```mermaid
erDiagram
    direction TB

    CATEGORIES ||--o{ POST_CATEGORIES : "includes"
    POSTS ||--|{ POST_CATEGORIES : "categorized in"

    USERS ||--o{ POSTS : "authors"
    POSTS ||--o{ COMMENTS : "contains"
    USERS ||--o{ COMMENTS : "writes"

    POSTS ||--o{ POST_VOTES : "rates"
    USERS ||--o{ POST_VOTES : "casts"

    COMMENTS ||--o{ COMMENT_VOTES : "rates"
    USERS ||--o{ COMMENT_VOTES : "casts"

    POSTS ||--o{ POST_FAVORITES : "saved in"
    USERS ||--o{ POST_FAVORITES : "favorites"

    USERS ||--o{ USER_SESSIONS : "owns"

    CATEGORIES {
        INTEGER id PK "Unique category ID"
        TEXT name UK "Category name (e.g., Book, Genre)"
    }

    POST_CATEGORIES {
        INTEGER post_id PK,FK "Reference to POSTS.id (CASCADE)"
        INTEGER category_id PK,FK "Reference to CATEGORIES.id (CASCADE)"
    }

    POSTS {
        INTEGER id PK "Unique post ID"
        INTEGER user_id FK "Author reference to USERS.id (CASCADE)"
        TEXT title "Post title"
        TEXT content "Post text content"
        DATETIME created_at "Creation timestamp"
    }

    USERS {
        INTEGER id PK "Unique user ID"
        TEXT email UK "Unique email address"
        TEXT username UK "Unique display username"
        TEXT pwd_hash "Password hash (managed by goauth)"
        DATETIME created_at "Registration timestamp"
    }

    USER_SESSIONS {
        INTEGER session_id PK "Auto-incrementing session ID"
        INTEGER user_id FK "Reference to USERS.id (CASCADE)"
        TEXT refresh_token UK "Unique refresh token"
        TEXT valid_until "Expiration timestamp"
    }

    COMMENTS {
        INTEGER id PK "Unique comment ID"
        INTEGER post_id FK "Parent post reference to POSTS.id (CASCADE)"
        INTEGER user_id FK "Author reference to USERS.id (CASCADE)"
        TEXT content "Comment text content"
        DATETIME created_at "Creation timestamp"
    }

    POST_VOTES {
        INTEGER user_id PK,FK "User reference to USERS.id (CASCADE)"
        INTEGER post_id PK,FK "Target post reference to POSTS.id (CASCADE)"
        INTEGER vote "Vote value: +1 (like) or -1 (dislike)"
        DATETIME created_at "Timestamp of vote"
    }

    COMMENT_VOTES {
        INTEGER user_id PK,FK "User reference to USERS.id (CASCADE)"
        INTEGER comment_id PK,FK "Target comment reference to COMMENTS.id (CASCADE)"
        INTEGER vote "Vote value: +1 (like) or -1 (dislike)"
        DATETIME created_at "Timestamp of vote"
    }

    POST_FAVORITES {
        INTEGER user_id PK,FK "User reference to USERS.id (CASCADE)"
        INTEGER post_id PK,FK "Target post reference to POSTS.id (CASCADE)"
        DATETIME created_at "Timestamp when favorited"
    }
```

---

## 2. Table Specifications & Relationships

### `posts`

Discussion threads created by users.

- **Primary Key**: `id INTEGER PRIMARY KEY`
- **Foreign Key**: `user_id` -> `users(id)` `ON DELETE CASCADE`
- **Columns**: `id`, `user_id`, `title`, `content`, `created_at`
- **Relationships**:
  - `M : N` with `categories` through `post_categories`.
  - `1 : N` with `comments`.
  - `1 : N` with `post_votes`.
  - `1 : N` with `post_favorites`.

---

### `users`

Registered forum members. Password hashing and authentication are handled via `goauth`.

- **Primary Key**: `id INTEGER PRIMARY KEY`
- **Unique Constraints**: `email UNIQUE`, `username UNIQUE`
- **Columns**: `id`, `email`, `username`, `pwd_hash`, `created_at`
- **Relationships**:
  - `1 : N` with `posts` (A user authors multiple posts).
  - `1 : N` with `comments` (A user writes multiple comments).
  - `1 : N` with `post_votes` & `comment_votes` (A user can vote on posts and comments).
  - `1 : N` with `post_favorites` (A user can favorite multiple posts).
  - `1 : N` with `user_sessions` (A user can have multiple active sessions).

---

### `comments`

Replies posted under specific threads.

- **Primary Key**: `id INTEGER PRIMARY KEY`
- **Foreign Keys**:
  - `post_id` -> `posts(id)` `ON DELETE CASCADE`
  - `user_id` -> `users(id)` `ON DELETE CASCADE`
- **Columns**: `id`, `post_id`, `user_id`, `content`, `created_at`
- **Relationships**:
  - `1 : N` with `comment_votes`.

---

### `categories`

Fixed discussion channels / themes.

- **Primary Key**: `id INTEGER PRIMARY KEY`
- **Unique Constraints**: `name UNIQUE`
- **Default Seed Data**:
  1. `Book`
  2. `Genre`
  3. `In-depth Analysis`
  4. `Character Study`
  5. `Author Interview`

---

### `post_categories` (Junction Table)

Connects posts with one or more categories (M:N).

- **Composite Primary Key**: `(post_id, category_id)`
- **Foreign Keys**:
  - `post_id` -> `posts(id)` `ON DELETE CASCADE`
  - `category_id` -> `categories(id)` `ON DELETE CASCADE`

---

### `post_votes` & `comment_votes` (Likes-Dislikes Tables)

Enforces mutual exclusivity for likes (+1) and dislikes (-1) per user per item.

- **Composite Primary Keys**:
  - `post_votes`: `(user_id, post_id)`
  - `comment_votes`: `(user_id, comment_id)`
- **Check Constraints**: `CHECK(vote IN (1, -1))`
- **Foreign Keys**: `ON DELETE CASCADE` on all user and target IDs.

---

### `post_favorites` (Favorites Table)

Stores posts bookmarked by users.

- **Composite Primary Key**: `(user_id, post_id)`
- **Foreign Keys**:
  - `user_id` -> `users(id)` `ON DELETE CASCADE`
  - `post_id` -> `posts(id)` `ON DELETE CASCADE`
- **Columns**: `user_id`, `post_id`, `created_at`
- **Indexes**: `idx_post_favorites_post` on `post_id`
- **Relationships**:
  - `M : N` between `users` and `posts` through `post_favorites`.

---

### `user_sessions` (Auth Session Storage)

Stores active user sessions and refresh tokens (managed by `goauth`).

- **Primary Key**: `session_id INTEGER PRIMARY KEY AUTOINCREMENT`
- **Foreign Keys**:
  - `user_id` -> `users(id)` `ON DELETE CASCADE`
- **Columns**: `session_id`, `user_id`, `refresh_token`, `valid_until`
- **Indexes**:
  - `idx_user_sessions_refresh_token` (UNIQUE on `refresh_token WHERE refresh_token <> ''`)
  - `idx_user_sessions_user_id` on `user_id`
- **Relationships**:
  - `N : 1` with `users`.
