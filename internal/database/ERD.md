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
        DATETIME created_at "Registration timestamp"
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

---

### `users`

Registered forum members.

- **Primary Key**: `id INTEGER PRIMARY KEY`
- **Unique Constraints**: `email UNIQUE`, `username UNIQUE`
- **Columns**: `id`, `email`, `username`, `created_at`
- **Relationships**:
  - `1 : N` with `posts` (A user authors multiple posts).
  - `1 : N` with `comments` (A user writes multiple comments).
  - `1 : N` with `post_votes` & `comment_votes` (A user can vote on posts and comments).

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
