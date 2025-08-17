package zoomi

import (
	"fmt"
)

func ShowUserInfo() error {
	userInfo, err := getValidatedUserInfo()
	if err != nil {
		return err
	}

	fmt.Printf("username: %s\n", userInfo.Username)
	fmt.Printf("email: %s\n", userInfo.Email)
	fmt.Printf("plan: %s\n", userInfo.Subscription.Plan)
	fmt.Printf("general points: %v\n", userInfo.Subscription.Points)
	fmt.Printf("ZoomEye points: %v\n", userInfo.Subscription.ZoomEyePoints)
	fmt.Printf("valid until: %s\n", userInfo.Subscription.EndDate)

	return nil
}
