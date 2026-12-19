package model

// [LLM Hub BEGIN: Casdoor 邮箱同步] -- LLM Hub

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// SyncProviderEmailWithTx sets the account email to an address the identity
// provider has verified. It returns the previous email and whether the email
// was changed. An address that another account already uses leaves the email
// unchanged without an error, so the login that carries it can still finish.
func SyncProviderEmailWithTx(tx *gorm.DB, userID int, email string) (string, bool, error) {
	email = NormalizeEmail(email)
	if userID <= 0 || common.Validate.Var(email, "required,email,max=50") != nil {
		return "", false, nil
	}
	if err := lockNormalizedEmail(tx, email); err != nil {
		return "", false, err
	}
	var user User
	if err := tx.Select("id", "email").Where("id = ?", userID).First(&user).Error; err != nil {
		return "", false, err
	}
	if NormalizeEmail(user.Email) == email {
		return user.Email, false, nil
	}
	if err := ensureEmailAvailableWithTx(tx, email, userID); err != nil {
		if errors.Is(err, ErrEmailAlreadyTaken) {
			return user.Email, false, nil
		}
		return "", false, err
	}
	if err := tx.Model(&User{}).Where("id = ?", userID).Update("email", email).Error; err != nil {
		return "", false, err
	}
	return user.Email, true, nil
}

// SyncProviderEmail runs SyncProviderEmailWithTx in its own transaction.
func SyncProviderEmail(userID int, email string) (string, bool, error) {
	var previous string
	var synced bool
	err := DB.Transaction(func(tx *gorm.DB) error {
		var err error
		previous, synced, err = SyncProviderEmailWithTx(tx, userID, email)
		return err
	})
	return previous, synced, err
}

// [LLM Hub END: Casdoor 邮箱同步] -- LLM Hub
