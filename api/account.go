package api

import (
	"context"
	"fmt"
)

func (c *Client) GetUserInfo(ctx context.Context) (*UserInfo, error) {
	var resp UserInfoResponse
	err := c.post(ctx, "/v2/userinfo", nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	return &resp.Data, nil
}

func (c *Client) GetAPIKeyInfo(ctx context.Context) (*UserInfo, error) {
	return c.GetUserInfo(ctx)
}

func (c *Client) GetResourceInfo(ctx context.Context) (*UserInfo, error) {
	return c.GetUserInfo(ctx)
}

func (c *Client) GetQuota(ctx context.Context) (*UserInfo, error) {
	return c.GetUserInfo(ctx)
}

func (c *Client) GetRemainingQuota(ctx context.Context) (int, error) {
	userInfo, err := c.GetUserInfo(ctx)
	if err != nil {
		return 0, err
	}
	points := 0
	if userInfo.Subscription.Points != nil {
		switch v := userInfo.Subscription.Points.(type) {
		case string:
			if v != "" {
				if _, err := fmt.Sscanf(v, "%d", &points); err != nil {
					return 0, fmt.Errorf("failed to parse points: %w", err)
				}
			}
		case float64:
			points = int(v)
		case int:
			points = v
		}
	}
	return points, nil
}

func (c *Client) GetAccountStatus(ctx context.Context) (*UserInfo, error) {
	return c.GetUserInfo(ctx)
}

func (c *Client) ValidateAPIKey(ctx context.Context) (bool, error) {
	_, err := c.GetUserInfo(ctx)
	if err != nil {
		return false, nil
	}
	return true, nil
}

func (c *Client) GetAPIKeyPermissions(ctx context.Context) ([]string, error) {
	userInfo, err := c.GetUserInfo(ctx)
	if err != nil {
		return nil, err
	}
	permissions := []string{userInfo.Subscription.Plan}
	return permissions, nil
}

func (c *Client) GetAPIKeyExpiry(ctx context.Context) (*UserInfo, error) {
	return c.GetUserInfo(ctx)
}