-- Uploaded images (TD §4, §8). The worker fills `variants` with the WebP sizes.

CREATE TABLE images (
    id           CHAR(36)     NOT NULL DEFAULT (UUID()),
    storage_key  VARCHAR(512) NOT NULL,                     -- originals/<id>.<ext> in R2 / MinIO
    variants     JSON         NULL,                         -- {"320": "img/<id>/320.webp", ...}
    width        INT UNSIGNED NULL,
    height       INT UNSIGNED NULL,
    mime         VARCHAR(50)  NOT NULL,
    bytes        BIGINT UNSIGNED NOT NULL DEFAULT 0,
    alt          VARCHAR(255) NOT NULL DEFAULT '',          -- FR-CAT-32
    status       VARCHAR(12)  NOT NULL DEFAULT 'processing',
    uploaded_by  CHAR(36)     NULL,
    created_at   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_images_storage_key (storage_key),
    CONSTRAINT chk_images_status CHECK (status IN ('processing', 'ready', 'failed'))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
