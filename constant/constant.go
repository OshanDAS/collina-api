package constant

// CommonResponse is what every usecase returns to its transport handler.
type CommonResponse struct {
	Result     interface{} `json:"result"`
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	ResourceId string      `json:"resourceId"`
}

// SearchResult is the `data` of list endpoints.
type SearchResult struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"perPage"`
	Result  interface{} `json:"result"`
}

// Paging defaults (TD §5: per_page max 100).
const (
	PageOne        = 1
	PageSize       = 20
	MaxPageSize    = 100
	MaxRelated     = 8   // FR-CAT-20
	ShortDescLimit = 160 // FR-CAT-10
)

// Member roles (SRS §2) — values stored in members.role.
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleEditor     = "editor"
	RoleSales      = "sales"
)

// Member status.
const (
	MemberStatusActive    = "active"
	MemberStatusInvited   = "invited"
	MemberStatusSuspended = "suspended"
)

// Auth token purpose.
const (
	TokenPurposeInvite = "invite"
	TokenPurposeReset  = "reset"
)

// Product fields.
const (
	ProductStatusDraft     = "draft"
	ProductStatusPublished = "published"
	ProductStatusArchived  = "archived"

	VisibilityPublic = "public"
	VisibilityHidden = "hidden"

	ProductTypeOrganic      = "organic"
	ProductTypeConventional = "conventional"
	ProductTypeBoth         = "both"

	AvailabilityInStock    = "in_stock"
	AvailabilityOnRequest  = "on_request"
	AvailabilityOutOfStock = "out_of_stock"
)

// Badge groups.
const (
	BadgeGroupCertification = "certification"
	BadgeGroupDietary       = "dietary"
	BadgeGroupQuality       = "quality"
)

// Image processing status.
const (
	ImageStatusProcessing = "processing"
	ImageStatusReady      = "ready"
	ImageStatusFailed     = "failed"
)

// Enquiry fields.
const (
	EnquiryTypeProduct = "product"
	EnquiryTypeGeneral = "general" // contact-form messages (FR-ENQ-05)

	EnquiryStatusNew        = "new"
	EnquiryStatusInProgress = "in_progress"
	EnquiryStatusReplied    = "replied"
	EnquiryStatusWon        = "won"
	EnquiryStatusLost       = "lost"
	EnquiryStatusSpam       = "spam"

	EnquiryEventReceived      = "received"
	EnquiryEventAckSent       = "ack_sent"
	EnquiryEventAlertSent     = "alert_sent"
	EnquiryEventStatusChanged = "status_changed"
	EnquiryEventReplySent     = "reply_sent"

	EnquiryOverdueHours = 24 // FR-ENQ-04
)

// Settings groups (settings.setting_key).
const (
	SettingCompany      = "company"
	SettingBranding     = "branding"
	SettingWebsite      = "website"
	SettingEnquiryForm  = "enquiry_form"
	SettingNotification = "notifications"
	SettingContact      = "contact"
	SettingWhatsApp     = "whatsapp"
	SettingSocial       = "social"
)
