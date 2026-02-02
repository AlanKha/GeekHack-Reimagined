package authorization

// Role represents a user role in the system
type Role string

const (
	RoleUser      Role = "user"      // Regular user
	RoleModerator Role = "moderator" // Can moderate content
	RoleAdmin     Role = "admin"     // Full access
)

// IsValid checks if a role is valid
func (r Role) IsValid() bool {
	switch r {
	case RoleUser, RoleModerator, RoleAdmin:
		return true
	default:
		return false
	}
}

// String returns the string representation of a role
func (r Role) String() string {
	return string(r)
}
