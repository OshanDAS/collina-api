-- Site settings and redirects (TD §4, SRS §8–9).

-- One row per settings group: company, branding, website, enquiry_form, notifications, contact, whatsapp, social.
CREATE TABLE settings (
    id           CHAR(36)    NOT NULL DEFAULT (UUID()),
    setting_key  VARCHAR(50) NOT NULL,
    value        JSON        NOT NULL,
    updated_by   CHAR(36)    NULL,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_settings_key (setting_key)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- Old-site URL → new URL (FR-MIG-06). Filled by the migration; admin screen comes later.
CREATE TABLE redirects (
    id           CHAR(36)          NOT NULL DEFAULT (UUID()),
    source_host  VARCHAR(100)      NOT NULL DEFAULT '',     -- '' = any host; else cinnacollina.com / cielaan.com
    source_path  VARCHAR(600)      NOT NULL,                -- normalised: leading slash, no trailing slash, lowercase
    destination  VARCHAR(1000)     NOT NULL,                -- path on the new site or absolute URL
    code         SMALLINT UNSIGNED NOT NULL DEFAULT 301,
    hits         BIGINT UNSIGNED   NOT NULL DEFAULT 0,
    last_hit_at  DATETIME(3)       NULL,
    active       BOOLEAN           NOT NULL DEFAULT TRUE,
    created_at   DATETIME(3)       NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3)       NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_redirects_source (source_host, source_path),
    CONSTRAINT chk_redirects_code CHECK (code IN (301, 302))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
