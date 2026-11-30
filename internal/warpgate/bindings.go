package warpgate

import "fmt"

// UserRole binding operations.

// UserRoleExpiry is the body of the add/update user-role calls. A nil ExpiresAt
// makes the assignment permanent.
type UserRoleExpiry struct {
	ExpiresAt *string `json:"expires_at"` // RFC 3339
}

// CreateUserRole grants the role with its expiry in the same call, so a crash before a later
// UpdateUserRole can't leave a permanent assignment. Warpgate keeps the stored expiry when the
// assignment is already active.
func (c *Client) CreateUserRole(userID, roleID string, expiresAt *string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/users/%s/roles/%s", userID, roleID), UserRoleExpiry{ExpiresAt: expiresAt})
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode == 409 {
		return nil
	}
	if resp.StatusCode >= 400 {
		return &APIError{StatusCode: resp.StatusCode, Body: "failed to create user-role binding"}
	}
	return nil
}

// UpdateUserRole sets or clears the expiry of an existing user-role assignment.
func (c *Client) UpdateUserRole(userID, roleID string, expiresAt *string) error {
	return c.Put(fmt.Sprintf("/users/%s/roles/%s", userID, roleID), UserRoleExpiry{ExpiresAt: expiresAt}, nil)
}

func (c *Client) DeleteUserRole(userID, roleID string) error {
	return c.Delete(fmt.Sprintf("/users/%s/roles/%s", userID, roleID))
}

func (c *Client) ListUserRoles(userID string) ([]Role, error) {
	var roles []Role
	if err := c.Get(fmt.Sprintf("/users/%s/roles", userID), &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

// TargetRole binding operations.

func (c *Client) CreateTargetRole(targetID, roleID string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/targets/%s/roles/%s", targetID, roleID), nil)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode == 409 {
		return nil
	}
	if resp.StatusCode >= 400 {
		return &APIError{StatusCode: resp.StatusCode, Body: "failed to create target-role binding"}
	}
	return nil
}

func (c *Client) DeleteTargetRole(targetID, roleID string) error {
	return c.Delete(fmt.Sprintf("/targets/%s/roles/%s", targetID, roleID))
}

func (c *Client) ListTargetRoles(targetID string) ([]Role, error) {
	var roles []Role
	if err := c.Get(fmt.Sprintf("/targets/%s/roles", targetID), &roles); err != nil {
		return nil, err
	}
	return roles, nil
}
