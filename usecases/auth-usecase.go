package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/OshanDAS/collina-api/common"
	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/constant"
	"github.com/OshanDAS/collina-api/jobs"
	"github.com/OshanDAS/collina-api/keys"
	"github.com/OshanDAS/collina-api/pkg/apptime"
	"github.com/OshanDAS/collina-api/pkg/cache"
	"github.com/OshanDAS/collina-api/pkg/codes"
	error_handler "github.com/OshanDAS/collina-api/pkg/error_handler"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/password"
	"github.com/OshanDAS/collina-api/pkg/token"
	"github.com/OshanDAS/collina-api/repositories"
	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/OshanDAS/collina-api/templates/email"
	"github.com/OshanDAS/collina-api/transport/http/endpoint"
	"github.com/OshanDAS/collina-api/usecases/tob"
	"github.com/google/uuid"
	"github.com/upper/db/v4"
)

// AuthUsecase handles sign-in, sessions, password resets and invitations (SRS §5, TD §6).
type AuthUsecase struct{}

// Paths of the admin panel screens that emailed links open.
const (
	InvitePath = "/invite/"
	ResetPath  = "/reset-password/"
)

// lastSeenEvery limits how often an active session is written to (sliding expiry, last seen).
const lastSeenEvery = time.Minute

// Messages shown to the user. Wrong email and wrong password share one message on purpose.
const (
	msgInvalidCredentials = "Incorrect email or password"
	msgLinkExpired        = "This link has expired or has already been used"
	msgSignInRequired     = "Sign in required"
)

func linkExpiredError(detail string) error {
	return error_handler.NewNotFoundError(msgLinkExpired, codes.LinkExpired, detail)
}

// ---------------------------------------------------------------------------------------------
// Sign in / out
// ---------------------------------------------------------------------------------------------

// Login checks the credentials and starts a session (FR-AUTH-01/02).
// (POST /v1/admin/auth/login)
func (uc AuthUsecase) Login(ctx context.Context, body endpoint.LoginRequest, client tob.ClientInfo) (constant.CommonResponse, *tob.NewSession, error) {
	l := logger.From(ctx)
	sec := appConfig.AppConfig.Security
	emailAddr := common.NormalizeEmail(body.Email)
	if !common.IsValidEmail(emailAddr) {
		return constant.CommonResponse{}, nil, error_handler.NewValidationError("Please check the highlighted fields", map[string]string{"email": "Enter a valid email address"})
	}

	// Per-IP limit on attempts, whatever the email.
	if err := rateLimit(ctx, "ratelimit:login:ip:"+client.IP, sec.LoginIPMaxAttempts, sec.LoginIPWindow); err != nil {
		return constant.CommonResponse{}, nil, err
	}

	// FR-AUTH-02: an email with too many failures is blocked, even with the right password.
	lockKey := "lockout:login:" + emailKey(emailAddr)
	if failures, ttl, err := cache.Peek(ctx, lockKey); err != nil {
		l.Warn("Login lockout check skipped: Redis unavailable", logger.SetError(err))
	} else if failures >= int64(sec.LoginMaxFailures) {
		return constant.CommonResponse{}, nil, error_handler.NewTooManyRequestsErrorRetry(
			fmt.Sprintf("Too many failed attempts. Try again in %s.", humanDuration(ttl)), ttl, "login locked for email")
	}

	member, err := repositories.DataRepository.Member.FindByEmail(emailAddr, nil)
	if err != nil && !repositories.IsNotFound(err) {
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("find member: " + err.Error())
	}
	if member == nil || member.PasswordHash == nil {
		password.VerifyDummy(body.Password) // same timing as a real check
		uc.recordLoginFailure(ctx, lockKey)
		return constant.CommonResponse{}, nil, error_handler.NewAuthenticationErrorCode(msgInvalidCredentials, codes.InvalidCredentials, "unknown email or invite not accepted")
	}
	ok, err := password.Verify(body.Password, *member.PasswordHash)
	if err != nil {
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("verify password: " + err.Error())
	}
	if !ok {
		uc.recordLoginFailure(ctx, lockKey)
		return constant.CommonResponse{}, nil, error_handler.NewAuthenticationErrorCode(msgInvalidCredentials, codes.InvalidCredentials, "wrong password")
	}
	if member.Status != constant.MemberStatusActive {
		return constant.CommonResponse{}, nil, error_handler.NewAuthenticationErrorCode("Your account is suspended. Contact an administrator.", codes.InvalidCredentials, "member status "+member.Status)
	}

	if err := cache.Del(ctx, lockKey); err != nil {
		l.Warn("Could not clear login failures", logger.SetError(err))
	}

	remember := common.Deref(body.Remember)
	var newSession *tob.NewSession
	err = repositories.DataRepository.Tx(func(tx db.Session) error {
		var txErr error
		newSession, txErr = uc.startSession(member, remember, client, tx)
		return txErr
	})
	if err != nil {
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("start session: " + err.Error())
	}

	l.Info("Member signed in", logger.SetString("memberId", member.ID), logger.SetBool("remember", remember))
	return constant.CommonResponse{Result: toAuthMember(member), Code: codes.OK, Message: "Signed in", ResourceId: member.ID}, newSession, nil
}

// recordLoginFailure counts a failed attempt. The 5th failure starts a full 15-minute lockout.
func (uc AuthUsecase) recordLoginFailure(ctx context.Context, lockKey string) {
	sec := appConfig.AppConfig.Security
	n, _, err := cache.Hit(ctx, lockKey, sec.LoginLockout)
	if err != nil {
		logger.From(ctx).Warn("Could not count failed login: Redis unavailable", logger.SetError(err))
		return
	}
	if n == int64(sec.LoginMaxFailures) {
		_ = cache.Expire(ctx, lockKey, sec.LoginLockout)
		logger.From(ctx).Warn("Login locked after too many failures", logger.SetString("lockKey", lockKey))
	}
}

// Logout deletes the current session.
// (POST /v1/admin/auth/logout)
func (uc AuthUsecase) Logout(ctx context.Context) (constant.CommonResponse, error) {
	session, ok := ctx.Value(keys.Session).(*domain.Session)
	if !ok || session == nil {
		return constant.CommonResponse{}, error_handler.NewAuthenticationError(msgSignInRequired, "no session in context")
	}
	if err := repositories.DataRepository.MemberSession.Delete(db.Cond{"id": session.ID}, nil); err != nil {
		return constant.CommonResponse{}, error_handler.NewInternalError("delete session: " + err.Error())
	}
	logger.From(ctx).Info("Member signed out", logger.SetString("memberId", session.MemberID))
	return constant.CommonResponse{Result: tob.ExecutionStatusResult{Result: true}, Code: codes.OK, Message: "Signed out"}, nil
}

// Me returns the signed-in member and their permissions.
// (GET /v1/admin/auth/me)
func (uc AuthUsecase) Me(ctx context.Context) (constant.CommonResponse, error) {
	member, ok := ctx.Value(keys.Member).(*domain.Member)
	if !ok || member == nil {
		return constant.CommonResponse{}, error_handler.NewAuthenticationError(msgSignInRequired, "no member in context")
	}
	return constant.CommonResponse{Result: toAuthMember(member), Code: codes.OK, Message: "OK", ResourceId: member.ID}, nil
}

// Authenticate resolves a session cookie into the member, for every request that needs a session.
// It rejects unknown and expired sessions and members who are no longer active, and extends the
// session while the member keeps using it. refreshed=true means the expiry moved, so the
// transport should send the cookie again (for "Remember me" cookies with a fixed Max-Age).
func (uc AuthUsecase) Authenticate(ctx context.Context, rawToken string) (member *domain.Member, session *domain.Session, refreshed bool, err error) {
	if !token.LooksValid(rawToken) {
		return nil, nil, false, errors.New("malformed session token")
	}
	repo := repositories.DataRepository
	session, err = repo.MemberSession.FindByTokenHash(token.Hash(rawToken), nil)
	if err != nil {
		if repositories.IsNotFound(err) {
			return nil, nil, false, errors.New("unknown session")
		}
		return nil, nil, false, fmt.Errorf("find session: %w", err)
	}
	now := apptime.Now()
	if !session.ExpiresAt.After(now) {
		_ = repo.MemberSession.Delete(db.Cond{"id": session.ID}, nil)
		return nil, nil, false, errors.New("session expired")
	}
	member, err = repo.Member.FindByID(session.MemberID, nil)
	if err != nil || member.Status != constant.MemberStatusActive {
		// Member removed or suspended: the session dies immediately (FR-TEAM-05).
		_ = repo.MemberSession.DeleteByMember(session.MemberID, "", nil)
		if err != nil && !repositories.IsNotFound(err) {
			return nil, nil, false, fmt.Errorf("find member: %w", err)
		}
		return nil, nil, false, errors.New("member missing or not active")
	}

	// Sliding expiry, written at most once a minute per session.
	if session.LastSeenAt == nil || now.Sub(*session.LastSeenAt) >= lastSeenEvery {
		session.ExpiresAt = now.Add(sessionTTL(session.Remember))
		session.LastSeenAt = &now
		if err := repo.MemberSession.Update(db.Cond{"id": session.ID},
			map[string]interface{}{"expires_at": session.ExpiresAt, "last_seen_at": now, "updated_at": now}, nil); err != nil {
			logger.From(ctx).Warn("Could not extend session", logger.SetError(err))
		} else {
			refreshed = true
		}
		if err := repo.Member.Update(db.Cond{"id": member.ID}, map[string]interface{}{"last_active_at": now}, nil); err != nil {
			logger.From(ctx).Warn("Could not update last_active_at", logger.SetError(err))
		}
		member.LastActiveAt = &now
	}
	return member, session, refreshed, nil
}

// startSession creates a session row and returns the raw token for the cookie.
func (uc AuthUsecase) startSession(member *domain.Member, remember bool, client tob.ClientInfo, tx db.Session) (*tob.NewSession, error) {
	raw, hash, err := token.New()
	if err != nil {
		return nil, err
	}
	now := apptime.Now()
	expires := now.Add(sessionTTL(remember))
	session := domain.Session{
		ID:         uuid.NewString(),
		MemberID:   member.ID,
		TokenHash:  hash,
		IP:         optional(client.IP, 45),
		UserAgent:  optional(client.UserAgent, 512),
		Remember:   remember,
		ExpiresAt:  expires,
		LastSeenAt: &now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := repositories.DataRepository.MemberSession.Create(&session, tx); err != nil {
		return nil, err
	}
	if err := repositories.DataRepository.Member.Update(db.Cond{"id": member.ID}, map[string]interface{}{"last_active_at": now}, tx); err != nil {
		return nil, err
	}
	member.LastActiveAt = &now
	return &tob.NewSession{Token: raw, Remember: remember, ExpiresAt: expires}, nil
}

// ---------------------------------------------------------------------------------------------
// Forgot / reset password
// ---------------------------------------------------------------------------------------------

// ForgotPassword emails a reset link when an active account exists. The answer is the same
// either way, so it can't be used to find out which emails have accounts (FR-AUTH-03).
// (POST /v1/admin/auth/forgot)
func (uc AuthUsecase) ForgotPassword(ctx context.Context, body endpoint.ForgotPasswordRequest, client tob.ClientInfo) (constant.CommonResponse, error) {
	l := logger.From(ctx)
	sec := appConfig.AppConfig.Security
	emailAddr := common.NormalizeEmail(body.Email)
	if !common.IsValidEmail(emailAddr) {
		return constant.CommonResponse{}, error_handler.NewValidationError("Please check the highlighted fields", map[string]string{"email": "Enter a valid email address"})
	}
	if err := rateLimit(ctx, "ratelimit:forgot:ip:"+client.IP, sec.ForgotIPMax, sec.ForgotIPWindow); err != nil {
		return constant.CommonResponse{}, err
	}
	// Resend timer per email; applied whether or not the account exists.
	if err := rateLimit(ctx, "ratelimit:forgot:email:"+emailKey(emailAddr), 1, sec.ForgotResendAfter); err != nil {
		return constant.CommonResponse{}, err
	}

	result := endpoint.ForgotPasswordResult{
		MaskedEmail:        common.MaskEmail(emailAddr),
		ResendAfterSeconds: int(sec.ForgotResendAfter.Seconds()),
	}
	response := constant.CommonResponse{Result: result, Code: codes.OK,
		Message: "If an account exists for this email, we've sent a link to reset the password."}

	member, err := repositories.DataRepository.Member.FindByEmail(emailAddr, nil)
	if err != nil {
		if !repositories.IsNotFound(err) {
			l.Error("Forgot password: member lookup failed", logger.SetError(err))
		}
		return response, nil
	}
	if member.Status != constant.MemberStatusActive || member.PasswordHash == nil {
		l.Info("Forgot password ignored: account not active", logger.SetString("memberId", member.ID))
		return response, nil
	}

	link, expires, err := uc.issueToken(member, constant.TokenPurposeReset, nil, nil)
	if err != nil {
		l.Error("Forgot password: could not create reset link", logger.SetError(err))
		return response, nil
	}
	if err := jobs.QueueEmail(ctx, email.PasswordReset, member.Email, map[string]interface{}{
		"Name":     member.Name,
		"Link":     link,
		"ValidFor": humanDuration(expires.Sub(apptime.Now()).Round(time.Minute)),
	}); err != nil {
		l.Error("Forgot password: could not queue email", logger.SetError(err))
	}
	return response, nil
}

// ResetPassword sets a new password from a reset link and signs the member in (FR-AUTH-04).
// (POST /v1/admin/auth/reset)
func (uc AuthUsecase) ResetPassword(ctx context.Context, body endpoint.ResetPasswordRequest, client tob.ClientInfo) (constant.CommonResponse, *tob.NewSession, error) {
	sec := appConfig.AppConfig.Security
	if err := rateLimit(ctx, "ratelimit:token:ip:"+client.IP, sec.TokenIPMax, sec.TokenIPWindow); err != nil {
		return constant.CommonResponse{}, nil, err
	}
	if msg := password.CheckStrength(body.Password); msg != "" {
		return constant.CommonResponse{}, nil, error_handler.NewValidationError("Please check the highlighted fields", map[string]string{"password": msg})
	}

	authToken, err := uc.usableToken(body.Token, constant.TokenPurposeReset)
	if err != nil {
		return constant.CommonResponse{}, nil, err
	}
	member, err := uc.tokenMember(authToken)
	if err != nil {
		return constant.CommonResponse{}, nil, err
	}
	if member.Status != constant.MemberStatusActive {
		return constant.CommonResponse{}, nil, linkExpiredError("member not active")
	}

	hash, err := password.Hash(body.Password) // slow on purpose; done before the transaction
	if err != nil {
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("hash password: " + err.Error())
	}
	signOutOthers := common.DerefOr(body.SignOutOtherDevices, true)

	var newSession *tob.NewSession
	err = repositories.DataRepository.Tx(func(tx db.Session) error {
		now := apptime.Now()
		used, err := repositories.DataRepository.AuthToken.MarkUsed(authToken.ID, now, tx)
		if err != nil {
			return err
		}
		if !used {
			return linkExpiredError("token used by a concurrent request")
		}
		if err := repositories.DataRepository.Member.Update(db.Cond{"id": member.ID},
			map[string]interface{}{"password_hash": hash, "updated_at": now}, tx); err != nil {
			return err
		}
		if signOutOthers {
			if err := repositories.DataRepository.MemberSession.DeleteByMember(member.ID, "", tx); err != nil {
				return err
			}
		}
		newSession, err = uc.startSession(member, false, client, tx)
		return err
	})
	if err != nil {
		if _, isAppErr := error_handler.As(err); isAppErr {
			return constant.CommonResponse{}, nil, err
		}
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("reset password: " + err.Error())
	}
	_ = cache.Del(ctx, "lockout:login:"+emailKey(member.Email))

	logger.From(ctx).Info("Password reset", logger.SetString("memberId", member.ID), logger.SetBool("signedOutOthers", signOutOthers))
	return constant.CommonResponse{Result: toAuthMember(member), Code: codes.OK, Message: "Your password has been changed", ResourceId: member.ID}, newSession, nil
}

// CheckToken tells the Reset Password screen whether its link still works (FR-AUTH-07).
// (GET /v1/admin/auth/token/{token})
func (uc AuthUsecase) CheckToken(ctx context.Context, rawToken string, client tob.ClientInfo) (constant.CommonResponse, error) {
	sec := appConfig.AppConfig.Security
	if err := rateLimit(ctx, "ratelimit:token:ip:"+client.IP, sec.TokenIPMax, sec.TokenIPWindow); err != nil {
		return constant.CommonResponse{}, err
	}
	authToken, err := uc.usableToken(rawToken, "")
	if err != nil {
		return constant.CommonResponse{}, err
	}
	result := endpoint.TokenCheckResult{
		Purpose:     endpoint.TokenPurpose(authToken.Purpose),
		MaskedEmail: common.MaskEmail(authToken.Email),
		ExpiresAt:   authToken.ExpiresAt,
	}
	return constant.CommonResponse{Result: result, Code: codes.OK, Message: "OK"}, nil
}

// ---------------------------------------------------------------------------------------------
// Invitations
// ---------------------------------------------------------------------------------------------

// GetInvite returns what the Accept Invitation screen shows (FR-TEAM-03).
// (GET /v1/admin/auth/invite/{token})
func (uc AuthUsecase) GetInvite(ctx context.Context, rawToken string, client tob.ClientInfo) (constant.CommonResponse, error) {
	sec := appConfig.AppConfig.Security
	if err := rateLimit(ctx, "ratelimit:token:ip:"+client.IP, sec.TokenIPMax, sec.TokenIPWindow); err != nil {
		return constant.CommonResponse{}, err
	}
	authToken, err := uc.usableToken(rawToken, constant.TokenPurposeInvite)
	if err != nil {
		return constant.CommonResponse{}, err
	}
	member, err := uc.tokenMember(authToken)
	if err != nil {
		return constant.CommonResponse{}, err
	}
	if member.Status != constant.MemberStatusInvited {
		return constant.CommonResponse{}, linkExpiredError("member is not in invited state")
	}
	result := endpoint.InviteDetails{
		Email:     member.Email,
		Name:      member.Name,
		Role:      endpoint.MemberRole(inviteRole(authToken, member)),
		InvitedBy: uc.inviterName(authToken.CreatedBy),
		ExpiresAt: authToken.ExpiresAt,
	}
	return constant.CommonResponse{Result: result, Code: codes.OK, Message: "OK"}, nil
}

// AcceptInvite activates an invited member, sets their password and signs them in (FR-TEAM-03).
// (POST /v1/admin/auth/invite/{token})
func (uc AuthUsecase) AcceptInvite(ctx context.Context, rawToken string, body endpoint.AcceptInviteRequest, client tob.ClientInfo) (constant.CommonResponse, *tob.NewSession, error) {
	sec := appConfig.AppConfig.Security
	if err := rateLimit(ctx, "ratelimit:token:ip:"+client.IP, sec.TokenIPMax, sec.TokenIPWindow); err != nil {
		return constant.CommonResponse{}, nil, err
	}
	name := strings.TrimSpace(body.Name)
	fields := map[string]string{}
	if name == "" || len([]rune(name)) > 120 {
		fields["name"] = "Enter your name (up to 120 characters)"
	}
	if msg := password.CheckStrength(body.Password); msg != "" {
		fields["password"] = msg
	}
	if len(fields) > 0 {
		return constant.CommonResponse{}, nil, error_handler.NewValidationError("Please check the highlighted fields", fields)
	}

	authToken, err := uc.usableToken(rawToken, constant.TokenPurposeInvite)
	if err != nil {
		return constant.CommonResponse{}, nil, err
	}
	member, err := uc.tokenMember(authToken)
	if err != nil {
		return constant.CommonResponse{}, nil, err
	}
	if member.Status != constant.MemberStatusInvited {
		return constant.CommonResponse{}, nil, linkExpiredError("member is not in invited state")
	}

	hash, err := password.Hash(body.Password)
	if err != nil {
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("hash password: " + err.Error())
	}

	var newSession *tob.NewSession
	err = repositories.DataRepository.Tx(func(tx db.Session) error {
		now := apptime.Now()
		used, err := repositories.DataRepository.AuthToken.MarkUsed(authToken.ID, now, tx)
		if err != nil {
			return err
		}
		if !used {
			return linkExpiredError("token used by a concurrent request")
		}
		member.Name = name
		member.PasswordHash = &hash
		member.Status = constant.MemberStatusActive
		member.Role = inviteRole(authToken, member)
		if err := repositories.DataRepository.Member.Update(db.Cond{"id": member.ID}, map[string]interface{}{
			"name": member.Name, "password_hash": hash, "status": member.Status, "role": member.Role, "updated_at": now,
		}, tx); err != nil {
			return err
		}
		newSession, err = uc.startSession(member, false, client, tx)
		return err
	})
	if err != nil {
		if _, isAppErr := error_handler.As(err); isAppErr {
			return constant.CommonResponse{}, nil, err
		}
		return constant.CommonResponse{}, nil, error_handler.NewInternalError("accept invite: " + err.Error())
	}

	logger.From(ctx).Info("Invitation accepted", logger.SetString("memberId", member.ID), logger.SetString("role", member.Role))
	return constant.CommonResponse{Result: toAuthMember(member), Code: codes.OK, Message: "Welcome to Collina", ResourceId: member.ID}, newSession, nil
}

// InviteMember creates (or re-invites) a member and emails the invitation. At launch it is
// called by the `seed invite` command; the Team screens reuse it later (FR-TEAM-02/04).
// It returns the link so the command can print it. queueErr is set when the member and link were
// saved but the email couldn't be queued (e.g. Redis down); the link still works.
func (uc AuthUsecase) InviteMember(ctx context.Context, name, emailAddr, role string, invitedBy *domain.Member) (link string, queueErr error, err error) {
	name = strings.TrimSpace(name)
	emailAddr = common.NormalizeEmail(emailAddr)
	fields := map[string]string{}
	if name == "" || len([]rune(name)) > 120 {
		fields["name"] = "Enter a name (up to 120 characters)"
	}
	if !common.IsValidEmail(emailAddr) {
		fields["email"] = "Enter a valid email address"
	}
	if role != constant.RoleAdmin && role != constant.RoleEditor && role != constant.RoleSales {
		fields["role"] = "Choose admin, editor or sales"
	}
	if len(fields) > 0 {
		return "", nil, error_handler.NewValidationError("Please check the highlighted fields", fields)
	}

	repo := repositories.DataRepository
	member, err := repo.Member.FindByEmail(emailAddr, nil)
	switch {
	case err == nil && member.Status != constant.MemberStatusInvited:
		return "", nil, error_handler.NewConflictError("A member with this email already exists", codes.Conflict, "status "+member.Status)
	case err != nil && !repositories.IsNotFound(err):
		return "", nil, error_handler.NewInternalError("find member: " + err.Error())
	}

	var inviterID *string
	if invitedBy != nil {
		inviterID = &invitedBy.ID
	}
	now := apptime.Now()
	err = repo.Tx(func(tx db.Session) error {
		if member == nil {
			member = &domain.Member{
				ID: uuid.NewString(), Name: name, Email: emailAddr, Role: role,
				Status: constant.MemberStatusInvited, InvitedBy: inviterID, CreatedAt: now, UpdatedAt: now,
			}
			return repo.Member.Create(member, tx)
		}
		// Re-invite: update the pending member; issueToken cancels the previous link.
		member.Name, member.Role, member.InvitedBy = name, role, inviterID
		return repo.Member.Update(db.Cond{"id": member.ID},
			map[string]interface{}{"name": name, "role": role, "invited_by": inviterID, "updated_at": now}, tx)
	})
	if err != nil {
		return "", nil, error_handler.NewInternalError("save invited member: " + err.Error())
	}

	link, expires, err := uc.issueToken(member, constant.TokenPurposeInvite, &role, inviterID)
	if err != nil {
		return "", nil, error_handler.NewInternalError("create invite link: " + err.Error())
	}
	inviter := ""
	if invitedBy != nil {
		inviter = invitedBy.Name
	}
	queueErr = jobs.QueueEmail(ctx, email.Invitation, member.Email, map[string]interface{}{
		"Name":      member.Name,
		"InvitedBy": inviter,
		"Role":      roleLabel(role),
		"Link":      link,
		"ExpiresAt": formatLocal(expires),
	})
	logger.From(ctx).Info("Member invited", logger.SetString("memberId", member.ID), logger.SetString("role", role))
	return link, queueErr, nil
}

// CreateSuperAdmin creates the first Super Admin (FR-AUTH-08). It refuses to run when a
// Super Admin already exists, so it can only be used once. Called by `seed superadmin`.
func (uc AuthUsecase) CreateSuperAdmin(ctx context.Context, name, emailAddr, plain string) (*domain.Member, error) {
	name = strings.TrimSpace(name)
	emailAddr = common.NormalizeEmail(emailAddr)
	fields := map[string]string{}
	if name == "" || len([]rune(name)) > 120 {
		fields["name"] = "SEED_ADMIN_NAME is required (up to 120 characters)"
	}
	if !common.IsValidEmail(emailAddr) {
		fields["email"] = "SEED_ADMIN_EMAIL must be a valid email address"
	}
	if msg := password.CheckStrength(plain); msg != "" {
		fields["password"] = "SEED_ADMIN_PASSWORD: " + msg
	}
	if len(fields) > 0 {
		return nil, error_handler.NewValidationError("Invalid Super Admin details", fields)
	}

	repo := repositories.DataRepository
	if n, err := repo.Member.FindCount(db.Cond{"role": constant.RoleSuperAdmin}, nil); err != nil {
		return nil, error_handler.NewInternalError("count super admins: " + err.Error())
	} else if n > 0 {
		return nil, error_handler.NewConflictError("A Super Admin already exists; this command only runs once", codes.Conflict, "")
	}
	if _, err := repo.Member.FindByEmail(emailAddr, nil); err == nil {
		return nil, error_handler.NewConflictError("A member with this email already exists", codes.Conflict, "")
	} else if !repositories.IsNotFound(err) {
		return nil, error_handler.NewInternalError("find member: " + err.Error())
	}

	hash, err := password.Hash(plain)
	if err != nil {
		return nil, error_handler.NewInternalError("hash password: " + err.Error())
	}
	now := apptime.Now()
	member := &domain.Member{
		ID: uuid.NewString(), Name: name, Email: emailAddr, PasswordHash: &hash,
		Role: constant.RoleSuperAdmin, Status: constant.MemberStatusActive, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.Member.Create(member, nil); err != nil {
		return nil, error_handler.NewInternalError("create super admin: " + err.Error())
	}
	logger.From(ctx).Info("Super Admin created", logger.SetString("memberId", member.ID))
	return member, nil
}

// ---------------------------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------------------------

// issueToken cancels the member's open links of this purpose and creates a new one.
// It returns the full link to the admin panel screen.
func (uc AuthUsecase) issueToken(member *domain.Member, purpose string, role *string, createdBy *string) (string, time.Time, error) {
	raw, hash, err := token.New()
	if err != nil {
		return "", time.Time{}, err
	}
	sec := appConfig.AppConfig.Security
	ttl, path := sec.ResetTTL, ResetPath
	if purpose == constant.TokenPurposeInvite {
		ttl, path = sec.InviteTTL, InvitePath
	}
	now := apptime.Now()
	expires := now.Add(ttl)
	memberID := member.ID
	err = repositories.DataRepository.Tx(func(tx db.Session) error {
		if err := repositories.DataRepository.AuthToken.RevokeOpen(member.Email, purpose, now, tx); err != nil {
			return err
		}
		return repositories.DataRepository.AuthToken.Create(&domain.AuthToken{
			ID: uuid.NewString(), Purpose: purpose, Email: member.Email, MemberID: &memberID, Role: role,
			TokenHash: hash, ExpiresAt: expires, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
		}, tx)
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return appConfig.AppConfig.Service.AdminURL + path + raw, expires, nil
}

// usableToken finds a link that is unused and not expired. purpose "" accepts any purpose.
// Every failure gives the same LINK_EXPIRED answer (FR-AUTH-07).
func (uc AuthUsecase) usableToken(rawToken, purpose string) (*domain.AuthToken, error) {
	if !token.LooksValid(rawToken) {
		return nil, linkExpiredError("malformed token")
	}
	authToken, err := repositories.DataRepository.AuthToken.FindByHash(token.Hash(rawToken), nil)
	if err != nil {
		if repositories.IsNotFound(err) {
			return nil, linkExpiredError("unknown token")
		}
		return nil, error_handler.NewInternalError("find token: " + err.Error())
	}
	if purpose != "" && authToken.Purpose != purpose {
		return nil, linkExpiredError("wrong purpose " + authToken.Purpose)
	}
	if !authToken.IsUsable(apptime.Now()) {
		return nil, linkExpiredError("token used or expired")
	}
	return authToken, nil
}

// tokenMember loads the member a link belongs to.
func (uc AuthUsecase) tokenMember(authToken *domain.AuthToken) (*domain.Member, error) {
	if authToken.MemberID == nil {
		return nil, linkExpiredError("token has no member")
	}
	member, err := repositories.DataRepository.Member.FindByID(*authToken.MemberID, nil)
	if err != nil {
		if repositories.IsNotFound(err) {
			return nil, linkExpiredError("member no longer exists")
		}
		return nil, error_handler.NewInternalError("find member: " + err.Error())
	}
	return member, nil
}

// inviterName returns the inviter's name, or nil when unknown (no FKs: the row may be gone).
func (uc AuthUsecase) inviterName(createdBy *string) *string {
	if createdBy == nil {
		return nil
	}
	inviter, err := repositories.DataRepository.Member.FindByID(*createdBy, nil)
	if err != nil {
		return nil
	}
	return &inviter.Name
}

func inviteRole(authToken *domain.AuthToken, member *domain.Member) string {
	if authToken.Role != nil && constant.IsValidRole(*authToken.Role) {
		return *authToken.Role
	}
	return member.Role
}

// rateLimit returns a 429 once key passes limit in window. If Redis is down the request is
// allowed (and logged): an outage shouldn't lock everyone out of the admin.
func rateLimit(ctx context.Context, key string, limit int, window time.Duration) error {
	if limit <= 0 || window <= 0 {
		return nil
	}
	allowed, retryAfter, err := cache.Allow(ctx, key, int64(limit), window)
	if err != nil {
		logger.From(ctx).Warn("Rate limit skipped: Redis unavailable", logger.SetString("key", key), logger.SetError(err))
		return nil
	}
	if !allowed {
		return error_handler.NewTooManyRequestsErrorRetry(
			fmt.Sprintf("Too many requests. Try again in %s.", humanDuration(retryAfter)), retryAfter, "rate limit "+key)
	}
	return nil
}

// emailKey keeps raw email addresses out of Redis key names.
func emailKey(emailAddr string) string {
	return token.Hash(emailAddr)[:32]
}

func sessionTTL(remember bool) time.Duration {
	if remember {
		return appConfig.AppConfig.Security.SessionRememberTTL
	}
	return appConfig.AppConfig.Security.SessionTTL
}

func toAuthMember(m *domain.Member) endpoint.AuthMember {
	perms := constant.RolePermissions[m.Role]
	names := make([]string, len(perms))
	for i, p := range perms {
		names[i] = string(p)
	}
	id, _ := uuid.Parse(m.ID)
	return endpoint.AuthMember{
		Id:          id,
		Name:        m.Name,
		Email:       m.Email,
		Role:        endpoint.MemberRole(m.Role),
		Status:      endpoint.MemberStatus(m.Status),
		Permissions: names,
	}
}

func roleLabel(role string) string {
	switch role {
	case constant.RoleSuperAdmin:
		return "Super Admin"
	case constant.RoleAdmin:
		return "Admin"
	case constant.RoleEditor:
		return "Editor"
	case constant.RoleSales:
		return "Sales"
	}
	return role
}

// formatLocal shows a UTC time in the display time zone, e.g. "26 November 2026, 10:00 (Asia/Colombo)".
func formatLocal(t time.Time) string {
	return apptime.ToLocal(t).Format("2 January 2006, 15:04") + " (" + apptime.Location().String() + ")"
}

// humanDuration turns 3600s into "1 hour", 900s into "15 minutes", 30s into "30 seconds".
func humanDuration(d time.Duration) string {
	plural := func(n int, unit string) string {
		if n == 1 {
			return fmt.Sprintf("1 %s", unit)
		}
		return fmt.Sprintf("%d %ss", n, unit)
	}
	switch {
	case d >= time.Hour && d%time.Hour == 0:
		return plural(int(d/time.Hour), "hour")
	case d >= time.Minute:
		return plural(int((d+time.Minute-1)/time.Minute), "minute")
	default:
		s := int((d + time.Second - 1) / time.Second)
		if s < 1 {
			s = 1
		}
		return plural(s, "second")
	}
}

// optional trims s to max characters (not bytes, so UTF-8 stays valid) and returns nil for "".
func optional(s string, max int) *string {
	if s == "" {
		return nil
	}
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return &s
}
