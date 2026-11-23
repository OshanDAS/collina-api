-- Enquiries and contact messages (TD §4, SRS §7).
-- The UUID is the primary key; `number` is the human-facing #1001, #1002 ... (FR-ENQ-01).

CREATE TABLE enquiries (
    id                CHAR(36)        NOT NULL DEFAULT (UUID()),
    number            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    type              VARCHAR(10)     NOT NULL,             -- product | general (contact form)
    status            VARCHAR(20)     NOT NULL DEFAULT 'new',
    name              VARCHAR(120)    NOT NULL,
    company           VARCHAR(160)    NULL,
    email             VARCHAR(254)    NOT NULL,
    phone             VARCHAR(40)     NULL,                 -- WhatsApp/mobile with country code
    country           VARCHAR(100)    NULL,
    business_type     VARCHAR(60)     NULL,
    shipping_terms    VARCHAR(20)     NULL,                 -- FOB, CIF ...
    enquiry_type      VARCHAR(60)     NULL,                 -- contact form "enquiry type"
    message           TEXT            NULL,
    wants_sample      BOOLEAN         NOT NULL DEFAULT FALSE,
    source_page       VARCHAR(500)    NULL,
    timezone          VARCHAR(64)     NULL,                 -- buyer's IANA time zone, for "local time" (FR-ENQ-07)
    ip                VARCHAR(45)     NULL,
    read_at           DATETIME(3)     NULL,                 -- NULL = unread (FR-ENQ-03)
    first_replied_at  DATETIME(3)     NULL,                 -- overdue flag (FR-ENQ-04) and response-time KPI
    created_at        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_enquiries_number (number),
    KEY idx_enquiries_status_created (status, created_at),
    KEY idx_enquiries_type (type),
    KEY idx_enquiries_email (email),
    KEY idx_enquiries_created (created_at),
    CONSTRAINT chk_enquiries_type   CHECK (type IN ('product', 'general')),
    CONSTRAINT chk_enquiries_status CHECK (status IN ('new', 'in_progress', 'replied', 'won', 'lost', 'spam'))
) ENGINE = InnoDB AUTO_INCREMENT = 1001 DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- Product and pack names are copied at submit time so history survives product edits/deletes.
CREATE TABLE enquiry_items (
    id              CHAR(36)      NOT NULL DEFAULT (UUID()),
    enquiry_id      CHAR(36)      NOT NULL,
    product_id      CHAR(36)      NULL,
    product_name    VARCHAR(200)  NOT NULL,
    pack_option_id  CHAR(36)      NULL,
    pack_label      VARCHAR(200)  NULL,                     -- e.g. "400 ml EOE can"
    quantity        DECIMAL(12,2) NULL,
    unit            VARCHAR(20)   NULL,
    sort_order      INT           NOT NULL DEFAULT 0,
    created_at      DATETIME(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_enquiry_items_enquiry (enquiry_id),
    KEY idx_enquiry_items_product (product_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- Timeline (FR-ENQ-10).
CREATE TABLE enquiry_events (
    id          CHAR(36)    NOT NULL DEFAULT (UUID()),
    enquiry_id  CHAR(36)    NOT NULL,
    kind        VARCHAR(20) NOT NULL,
    member_id   CHAR(36)    NULL,
    data        JSON        NULL,                           -- e.g. {"from": "new", "to": "replied"}
    created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_enquiry_events_enquiry (enquiry_id, created_at),
    CONSTRAINT chk_enquiry_events_kind CHECK (kind IN ('received', 'ack_sent', 'alert_sent', 'status_changed', 'reply_sent'))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
