-- Team and access (TD §4, SRS §5). All times are UTC.
-- Schema-wide rule: no foreign key constraints. Relationships are plain *_id columns (indexed where
-- they are queried); the usecases keep them consistent inside transactions.

CREATE TABLE members (
    id              CHAR(36)     NOT NULL DEFAULT (UUID()),
    name            VARCHAR(120) NOT NULL,
    email           VARCHAR(254) NOT NULL,
    password_hash   VARCHAR(255) NULL,                      -- NULL until the invitation is accepted
    role            VARCHAR(20)  NOT NULL,
    status          VARCHAR(20)  NOT NULL DEFAULT 'invited',
    last_active_at  DATETIME(3)  NULL,
    invited_by      CHAR(36)     NULL,
    created_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_members_email (email),
    KEY idx_members_role_status (role, status),
    CONSTRAINT chk_members_role   CHECK (role IN ('super_admin', 'admin', 'editor', 'sales')),
    CONSTRAINT chk_members_status CHECK (status IN ('active', 'invited', 'suspended'))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE sessions (
    id            CHAR(36)     NOT NULL DEFAULT (UUID()),
    member_id     CHAR(36)     NOT NULL,
    token_hash    CHAR(64)     NOT NULL,                    -- SHA-256 hex of the cookie token
    ip            VARCHAR(45)  NULL,
    user_agent    VARCHAR(512) NULL,
    remember      BOOLEAN      NOT NULL DEFAULT FALSE,
    expires_at    DATETIME(3)  NOT NULL,
    last_seen_at  DATETIME(3)  NULL,
    created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_sessions_token_hash (token_hash),
    KEY idx_sessions_member (member_id),
    KEY idx_sessions_expires (expires_at)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE auth_tokens (
    id          CHAR(36)     NOT NULL DEFAULT (UUID()),
    purpose     VARCHAR(10)  NOT NULL,                      -- invite | reset
    email       VARCHAR(254) NOT NULL,
    member_id   CHAR(36)     NULL,
    role        VARCHAR(20)  NULL,                          -- role granted by an invite
    token_hash  CHAR(64)     NOT NULL,
    expires_at  DATETIME(3)  NOT NULL,                      -- invite 72 h, reset 1 h (FR-AUTH-06)
    used_at     DATETIME(3)  NULL,                          -- single use; also set on revoke/resend
    created_by  CHAR(36)     NULL,
    created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_auth_tokens_hash (token_hash),
    KEY idx_auth_tokens_email_purpose (email, purpose),
    KEY idx_auth_tokens_member (member_id),
    CONSTRAINT chk_auth_tokens_purpose CHECK (purpose IN ('invite', 'reset'))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
