package constants

// Keys that end in a tenant ID must be built with utils.TenantCacheID, or with
// the company ID of the record itself when invalidating. Tenant 0 holds the
// unfiltered data served to platform admins.
const (
	PERMISSION_CACHE_KEY            = "permission:all"
	ROLE_CACHE_KEY                  = "role:all:%d"
	ROLE_PERMISSION_CACHE_KEY       = "role:permission:%d:%d" // tenant ID, role ID
	USER_CACHE_KEY                  = "user:%d"
	DEPARTMEN_CACHE_KEY             = "department:all:%d"
	SHIFT_CACHE_KEY                 = "shift:all:%d"
	LEAVE_TYPE_CACHE_KEY            = "leave_type:all:%d"
	COMPANY_PROFILE_CACHE_KEY       = "company:profile:%d"
	SUBSCRIPTION_FEATURES_CACHE_KEY = "subscription:features:%d"
)
