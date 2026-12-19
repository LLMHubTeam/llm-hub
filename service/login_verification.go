package service

import (
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"gorm.io/gorm"
)

const LoginVerificationTTL = 5 * time.Minute

type LoginChallenge struct {
	RequireVerification bool                       `json:"require_verification"`
	FlowToken           string                     `json:"flow_token"`
	ExpiresAt           int64                      `json:"expires_at"`
	Methods             []VerificationMethodOption `json:"methods"`
}

// LegacyGitHubMigration is a GitHub binding rewrite from the stored login name
// to the numeric account ID. On the login path it waits for the login
// verification and is written in the transaction that issues the session.
type LegacyGitHubMigration struct {
	GitHubID string
	LegacyID string
}

// [LLM Hub BEGIN: 登录完成后写入的账号变更] -- LLM Hub

// LoginPendingChanges are account updates that the primary authentication
// asked for and that are written only once the login completes: right before
// the session is created when no further factor is required, otherwise in the
// transaction that completes the login verification. When returned by the
// verification it lists only the changes that were written.
type LoginPendingChanges struct {
	GitHub *LegacyGitHubMigration
	// Email is a Casdoor-verified address for the account (see
	// CasdoorEmailToSync); PreviousEmail is set when it was written.
	Email         string
	PreviousEmail string
}

// [LLM Hub END: 登录完成后写入的账号变更] -- LLM Hub

// loginFlowPayload stays comparable; completion compares it with the bound copy.
type loginFlowPayload struct {
	AuthVersion int64  `json:"auth_version"`
	LoginMethod string `json:"login_method"`
	// The GitHub binding rewrite waiting for this verification, if any.
	PendingGitHubID       string `json:"pending_github_id,omitempty"`
	PendingGitHubLegacyID string `json:"pending_github_legacy_id,omitempty"`
	// [LLM Hub BEGIN: 登录完成后同步 Casdoor 邮箱] -- LLM Hub
	// The Casdoor email waiting for this verification, if any.
	PendingEmail string `json:"pending_email,omitempty"`
	// [LLM Hub END: 登录完成后同步 Casdoor 邮箱] -- LLM Hub
}

// LoginVerification is server-owned state read from a primary-authenticated flow.
// It is never constructed from a user ID or an authentication claim in a request.
type LoginVerification struct {
	Flow    *model.AuthFlow
	State   *model.UserVerificationState
	payload loginFlowPayload
}

// 原上游代码: func StartLoginVerification(user *model.User, loginMethod string, migration *LegacyGitHubMigration) (*LoginChallenge, error) { -- LLM Hub
func StartLoginVerification(user *model.User, loginMethod string, pending *LoginPendingChanges) (*LoginChallenge, error) { // -- LLM Hub
	// [LLM Hub BEGIN: 登录完成后写入的账号变更] -- LLM Hub
	var migration *LegacyGitHubMigration
	if pending != nil {
		migration = pending.GitHub
	}
	// [LLM Hub END: 登录完成后写入的账号变更] -- LLM Hub
	if user == nil || user.Id <= 0 || user.AuthVersion <= 0 || loginMethod == "" {
		return nil, model.ErrAuthFlowInvalid
	}
	state, err := model.GetUserVerificationState(user.Id)
	if err != nil {
		return nil, err
	}
	if state.Status != common.UserStatusEnabled || state.AuthVersion != user.AuthVersion {
		return nil, model.ErrUserSessionInactive
	}
	methods, err := securityVerificationPolicy(VerificationScopeLogin, *state)
	if err != nil || len(methods) == 0 {
		if err == nil && migration != nil {
			// The rewrite is written only after a verification, so a login that
			// no longer requires one cannot carry it.
			return nil, ErrVerificationUnavailable
		}
		return nil, err
	}
	available := false
	for _, method := range methods {
		available = available || method.Available
	}
	if !available {
		return nil, ErrVerificationUnavailable
	}
	payload := loginFlowPayload{AuthVersion: state.AuthVersion, LoginMethod: loginMethod}
	if migration != nil {
		payload.PendingGitHubID, payload.PendingGitHubLegacyID = migration.GitHubID, migration.LegacyID
	}
	// [LLM Hub BEGIN: 登录完成后同步 Casdoor 邮箱] -- LLM Hub
	if pending != nil {
		payload.PendingEmail = pending.Email
	}
	// [LLM Hub END: 登录完成后同步 Casdoor 邮箱] -- LLM Hub
	encoded, err := common.Marshal(payload)
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(LoginVerificationTTL)
	token, _, err := model.CreateAuthFlow(model.AuthFlowCreate{
		Purpose: model.AuthFlowPurposeLoginVerification, UserId: user.Id,
		Payload: string(encoded), ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, err
	}
	return &LoginChallenge{RequireVerification: true, FlowToken: token, ExpiresAt: expiresAt.Unix(), Methods: methods}, nil
}

func RequireLoginVerification(token, method string) (*LoginVerification, error) {
	flow, err := model.GetAuthFlow(token, model.AuthFlowMatch{Purpose: model.AuthFlowPurposeLoginVerification})
	if err != nil {
		return nil, err
	}
	var payload loginFlowPayload
	if err := common.UnmarshalJsonStr(flow.Payload, &payload); err != nil || payload.AuthVersion <= 0 || payload.LoginMethod == "" {
		return nil, model.ErrAuthFlowInvalid
	}
	state, err := model.GetUserVerificationState(flow.UserId)
	if err != nil {
		return nil, err
	}
	if state.Status != common.UserStatusEnabled || state.AuthVersion != payload.AuthVersion {
		return nil, model.ErrUserSessionInactive
	}
	if err := requireLoginVerificationMethod(state, method); err != nil {
		return nil, err
	}
	return &LoginVerification{Flow: flow, State: state, payload: payload}, nil
}

func requireLoginVerificationMethod(state *model.UserVerificationState, method string) error {
	methods, err := securityVerificationPolicy(VerificationScopeLogin, *state)
	if err != nil {
		return err
	}
	for _, option := range methods {
		if option.Method != method {
			continue
		}
		if !option.Available {
			return ErrVerificationUnavailable
		}
		return nil
	}
	return ErrProofMethod
}

// 原上游代码: func VerifyLoginCode(token, code, ip, userAgent string) (*AuthBundle, *LegacyGitHubMigration, error) { -- LLM Hub
func VerifyLoginCode(token, code, ip, userAgent string) (*AuthBundle, *LoginPendingChanges, error) { // -- LLM Hub
	verification, err := RequireLoginVerification(token, VerificationMethodTwoFA)
	if err != nil {
		return nil, nil, err
	}
	twoFA, err := model.GetTwoFAByUserId(verification.State.UserID)
	if err != nil {
		return nil, nil, err
	}
	if err := VerifyTwoFactorCode(twoFA, code); err != nil {
		return nil, nil, err
	}
	return CompleteLoginVerification(token, verification, VerificationMethodTwoFA, ip, userAgent)
}

// CompleteLoginVerification must only run after a concrete factor ceremony.
// Recheck the bound version and method while consuming the flow and creating the
// session atomically; a different request cannot reuse this authorization. The
// returned changes are non-nil when the flow's pending GitHub binding rewrite -- LLM Hub
// or Casdoor email was written together with the session. -- LLM Hub
// 原上游代码: returned migration is non-nil when the flow's pending GitHub binding rewrite was written together with the session. -- LLM Hub
// 原上游代码: func CompleteLoginVerification(token string, verification *LoginVerification, method, ip, userAgent string) (*AuthBundle, *LegacyGitHubMigration, error) { -- LLM Hub
func CompleteLoginVerification(token string, verification *LoginVerification, method, ip, userAgent string) (*AuthBundle, *LoginPendingChanges, error) { // -- LLM Hub
	if verification == nil || verification.Flow == nil || verification.State == nil {
		return nil, nil, model.ErrAuthFlowInvalid
	}
	session, refreshSecret, err := newLoginSession(verification.State.UserID, verification.payload.AuthVersion, verification.payload.LoginMethod, ip, userAgent)
	if err != nil {
		return nil, nil, err
	}
	var applied *LoginPendingChanges // -- LLM Hub（原上游代码: var migration *LegacyGitHubMigration）
	if err := model.CreateUserSessionFromLoginFlow(token, session, func(tx *gorm.DB, flow *model.AuthFlow, state *model.UserVerificationState) error {
		var payload loginFlowPayload
		if flow.Id != verification.Flow.Id || common.UnmarshalJsonStr(flow.Payload, &payload) != nil || payload != verification.payload {
			return model.ErrAuthFlowInvalid
		}
		if err := requireLoginVerificationMethod(state, method); err != nil {
			return err
		}
		// [LLM Hub BEGIN: 登录完成后写入 GitHub 绑定迁移和 Casdoor 邮箱] -- LLM Hub
		// 原上游代码:
		// if payload.PendingGitHubID == "" {
		// 	return nil
		// }
		// // A binding that was relinked while the challenge was open is left as it
		// // is and the login continues without the rewrite.
		// written, err := model.MigrateLegacyGitHubBindingWithTx(tx, state.UserID, payload.PendingGitHubLegacyID, payload.PendingGitHubID)
		// if err != nil {
		// 	return err
		// }
		// if written {
		// 	migration = &LegacyGitHubMigration{GitHubID: payload.PendingGitHubID, LegacyID: payload.PendingGitHubLegacyID}
		// }
		written := &LoginPendingChanges{}
		if payload.PendingGitHubID != "" {
			// A binding that was relinked while the challenge was open is left as it
			// is and the login continues without the rewrite.
			rewritten, err := model.MigrateLegacyGitHubBindingWithTx(tx, state.UserID, payload.PendingGitHubLegacyID, payload.PendingGitHubID)
			if err != nil {
				return err
			}
			if rewritten {
				written.GitHub = &LegacyGitHubMigration{GitHubID: payload.PendingGitHubID, LegacyID: payload.PendingGitHubLegacyID}
			}
		}
		if payload.PendingEmail != "" {
			previous, synced, err := model.SyncProviderEmailWithTx(tx, state.UserID, payload.PendingEmail)
			if err != nil {
				return err
			}
			if synced {
				written.Email, written.PreviousEmail = payload.PendingEmail, previous
			}
		}
		if written.GitHub != nil || written.Email != "" {
			applied = written
		}
		// [LLM Hub END: 登录完成后写入 GitHub 绑定迁移和 Casdoor 邮箱] -- LLM Hub
		return nil
	}); err != nil {
		return nil, nil, err
	}
	bundle, err := issueAuthBundle(session, session.SID+"."+refreshSecret, true)
	if err != nil {
		_, _ = model.RevokeUserSession(session.UserID, session.SID, "token_issue_failed")
		return nil, nil, err
	}
	return bundle, applied, nil // -- LLM Hub（原上游代码: return bundle, migration, nil）
}
