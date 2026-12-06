package shared

type AccountStatus string

const (
	AccountStatusPending    AccountStatus = "PENDING"
	AccountStatusActive     AccountStatus = "ACTIVE"
	AccountStatusInactive   AccountStatus = "INACTIVE"
	AccountStatusSuspended  AccountStatus = "SUSPENDED"
	AccountStatusTerminated AccountStatus = "TERMINATED"
)