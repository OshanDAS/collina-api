-- Catalogue (TD §4, SRS §6).
-- No foreign key constraints by design: relationships are plain *_id columns, and the usecases
-- check that referenced rows exist and delete or clear dependent rows in the same transaction.

CREATE TABLE categories (
    id                 CHAR(36)     NOT NULL DEFAULT (UUID()),
    parent_id          CHAR(36)     NULL,
    name               VARCHAR(120) NOT NULL,
    slug               VARCHAR(140) NOT NULL,
    short_description  VARCHAR(300) NOT NULL DEFAULT '',
    hero_image_id      CHAR(36)     NULL,
    card_image_id      CHAR(36)     NULL,
    -- Category page template content (FR-CAT-41, FR-PUB-12): eyebrow, title, subtitle, intro,
    -- section toggles, and section content (grades, applications, whyThis, packaging, faq).
    page_content       JSON         NULL,
    show_in_menu       BOOLEAN      NOT NULL DEFAULT TRUE,
    show_on_home       BOOLEAN      NOT NULL DEFAULT FALSE,
    sort_order         INT          NOT NULL DEFAULT 0,
    created_at         DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at         DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_categories_slug (slug),
    KEY idx_categories_parent_sort (parent_id, sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE brands (
    id              CHAR(36)     NOT NULL DEFAULT (UUID()),
    name            VARCHAR(120) NOT NULL,
    slug            VARCHAR(140) NOT NULL,
    logo_image_id   CHAR(36)     NULL,
    description     VARCHAR(500) NOT NULL DEFAULT '',
    accent_color    CHAR(7)      NULL,                      -- #RRGGBB
    website_url     VARCHAR(500) NULL,
    show_in_brands  BOOLEAN      NOT NULL DEFAULT TRUE,
    sort_order      INT          NOT NULL DEFAULT 0,
    created_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_brands_slug (slug),
    KEY idx_brands_sort (sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE badges (
    id             CHAR(36)     NOT NULL DEFAULT (UUID()),
    badge_group    VARCHAR(20)  NOT NULL,                   -- "group" is a reserved word in MySQL
    name           VARCHAR(120) NOT NULL,
    slug           VARCHAR(140) NOT NULL,
    description    VARCHAR(500) NOT NULL DEFAULT '',
    icon           VARCHAR(120) NULL,                       -- Lucide icon name or image key
    show_on_cards  BOOLEAN      NOT NULL DEFAULT TRUE,
    sort_order     INT          NOT NULL DEFAULT 0,
    created_at     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_badges_slug (slug),
    KEY idx_badges_group_sort (badge_group, sort_order),
    CONSTRAINT chk_badges_group CHECK (badge_group IN ('certification', 'dietary', 'quality'))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE products (
    id                   CHAR(36)     NOT NULL DEFAULT (UUID()),
    name                 VARCHAR(200) NOT NULL,
    slug                 VARCHAR(220) NOT NULL,
    sku                  VARCHAR(64)  NULL,                 -- unique when set (drafts may have none)
    gtin                 VARCHAR(14)  NULL,
    short_description    VARCHAR(160) NOT NULL DEFAULT '',  -- FR-CAT-10
    description_html     MEDIUMTEXT   NULL,                 -- sanitised rich text
    highlights           JSON         NULL,                 -- {"idealFor": [...], "whyChoose": [...]}
    type                 VARCHAR(20)  NOT NULL DEFAULT 'conventional',
    brand_id             CHAR(36)     NULL,
    primary_category_id  CHAR(36)     NULL,
    availability         VARCHAR(20)  NOT NULL DEFAULT 'on_request',
    status               VARCHAR(20)  NOT NULL DEFAULT 'draft',
    visibility           VARCHAR(10)  NOT NULL DEFAULT 'public',
    featured             BOOLEAN      NOT NULL DEFAULT FALSE,
    sort_order           INT          NOT NULL DEFAULT 0,
    published_at         DATETIME(3)  NULL,
    enquiry_enabled      BOOLEAN      NOT NULL DEFAULT TRUE,
    whatsapp_enabled     BOOLEAN      NOT NULL DEFAULT TRUE,
    whatsapp_number      VARCHAR(30)  NULL,                 -- override of the default number
    whatsapp_message     VARCHAR(500) NULL,                 -- supports {PRODUCT}, {URL}, {SKU}
    seo                  JSON         NULL,                 -- metaTitle, metaDescription, socialImageId, canonicalUrl, noIndex (FR-CAT-24)
    source_site          VARCHAR(20)  NULL,                 -- cinnacollina | cielaan | both (internal, FR-MIG-02)
    created_by           CHAR(36)     NULL,
    updated_by           CHAR(36)     NULL,                 -- "last edited by" (FR-CAT-15)
    created_at           DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at           DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_products_slug (slug),
    UNIQUE KEY uq_products_sku (sku),
    KEY idx_products_status_visibility (status, visibility),
    KEY idx_products_brand (brand_id),
    KEY idx_products_primary_category (primary_category_id),
    KEY idx_products_type (type),
    KEY idx_products_availability (availability),
    KEY idx_products_featured_sort (featured, sort_order),
    FULLTEXT KEY ft_products_search (name, sku, short_description),
    CONSTRAINT chk_products_type         CHECK (type IN ('organic', 'conventional', 'both')),
    CONSTRAINT chk_products_availability CHECK (availability IN ('in_stock', 'on_request', 'out_of_stock')),
    CONSTRAINT chk_products_status       CHECK (status IN ('draft', 'published', 'archived')),
    CONSTRAINT chk_products_visibility   CHECK (visibility IN ('public', 'hidden'))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE product_categories (
    product_id   CHAR(36) NOT NULL,
    category_id  CHAR(36) NOT NULL,
    PRIMARY KEY (product_id, category_id),
    KEY idx_product_categories_category (category_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE product_badges (
    product_id  CHAR(36) NOT NULL,
    badge_id    CHAR(36) NOT NULL,
    PRIMARY KEY (product_id, badge_id),
    KEY idx_product_badges_badge (badge_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- "key"/"value" are avoided as column names (key is reserved in MySQL).
CREATE TABLE product_specs (
    id          CHAR(36)     NOT NULL DEFAULT (UUID()),
    product_id  CHAR(36)     NOT NULL,
    spec_key    VARCHAR(100) NOT NULL,                      -- e.g. "Shelf life"
    spec_value  VARCHAR(500) NOT NULL,                      -- e.g. "24 months"
    sort_order  INT          NOT NULL DEFAULT 0,
    created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_product_specs_product (product_id, sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE product_pack_options (
    id          CHAR(36)     NOT NULL DEFAULT (UUID()),
    product_id  CHAR(36)     NOT NULL,
    size        VARCHAR(50)  NOT NULL,                      -- e.g. "400"
    unit        VARCHAR(20)  NOT NULL,                      -- e.g. "ml"
    packaging   VARCHAR(100) NOT NULL,                      -- e.g. "EOE can"
    moq         VARCHAR(100) NULL,                          -- e.g. "1 x 20ft container"
    is_default  BOOLEAN      NOT NULL DEFAULT FALSE,
    sort_order  INT          NOT NULL DEFAULT 0,
    created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_product_pack_options_product (product_id, sort_order),
    KEY idx_product_pack_options_packaging (packaging)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE product_images (
    product_id  CHAR(36) NOT NULL,
    image_id    CHAR(36) NOT NULL,
    sort_order  INT      NOT NULL DEFAULT 0,                -- 0 = cover (FR-CAT-31)
    PRIMARY KEY (product_id, image_id),
    KEY idx_product_images_sort (product_id, sort_order),
    KEY idx_product_images_image (image_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- Up to 8 related products in order (FR-CAT-20); the limit is enforced in code.
CREATE TABLE product_relations (
    product_id  CHAR(36) NOT NULL,
    related_id  CHAR(36) NOT NULL,
    sort_order  INT      NOT NULL DEFAULT 0,
    PRIMARY KEY (product_id, related_id),
    KEY idx_product_relations_related (related_id),
    CONSTRAINT chk_product_relations_not_self CHECK (product_id <> related_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
