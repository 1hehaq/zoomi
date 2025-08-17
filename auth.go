package zoomi

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"zoomi/api"

	"golang.org/x/term"
)

func getMaskedInput(prompt string) (string, error) {
	fmt.Print(prompt)
	fd := int(os.Stdin.Fd())
	oldState, err := term.GetState(fd)
	if err != nil {
		return "", fmt.Errorf("failed to get terminal state: %w", err)
	}
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer func() {
		term.Restore(fd, oldState)
		signal.Stop(sigChan)
	}()
	resultChan := make(chan string, 1)
	errChan := make(chan error, 1)
	go func() {
		bytePassword, err := term.ReadPassword(fd)
		if err != nil {
			errChan <- err
			return
		}
		resultChan <- string(bytePassword)
	}()
	select {
	case password := <-resultChan:
		fmt.Println()
		return password, nil
	case err := <-errChan:
		return "", fmt.Errorf("failed to read password: %w", err)
	case <-sigChan:
		fmt.Println()
		return "", fmt.Errorf("input cancelled")
	}
}

func validateAPIKey(apiKey string) error {
	client := api.NewClient(apiKey)
	ctx := context.Background()
	userInfo, err := client.GetUserInfo(ctx)
	if err != nil {
		LogFTL("given API key is invalid or expired, please reset and try a new key")
	}

	if err := SaveAPIKey(apiKey); err != nil {
		LogDEB("failed to save API key to config: %v", err)
	} else {
		configPath, _ := GetConfigPath()
		LogDEB("wrote the key into config file: %s", configPath)
	}

	LogINF("logged in as %s (Plan: %s)", userInfo.Username, userInfo.Subscription.Plan)
	return nil
}

func getValidatedUserInfo() (*api.UserInfo, error) {
	apiKey, err := GetAPIKey()
	if err != nil {
		apiKey, err = getMaskedInput("[   ] Enter your API key: ")
		if err != nil {
			return nil, fmt.Errorf("failed to get API key input: %w", err)
		}
		apiKey = strings.TrimSpace(apiKey)

		client := api.NewClient(apiKey)
		ctx := context.Background()
		userInfo, err := client.GetUserInfo(ctx)
		if err != nil {
			LogFTL("given API key is invalid or expired, please reset and try a new key")
		}

		if err := SaveAPIKey(apiKey); err != nil {
			LogDEB("failed to save API key to config: %v", err)
		} else {
			configPath, _ := GetConfigPath()
			LogDEB("wrote the key into config file: %s", configPath)
		}

		return userInfo, nil
	}

	client := api.NewClient(apiKey)
	ctx := context.Background()
	userInfo, err := client.GetUserInfo(ctx)
	if err != nil {
		LogFTL("given API key is invalid or expired, please reset and try a new key")
	}

	return userInfo, nil
}

func Authenticate() error {
	PrintBanner()
	LogINF("Get your API key from https://www.zoomeye.ai/profile")
	apiKey, err := getMaskedInput("[   ] Enter your API key: ")
	if err != nil {
		return fmt.Errorf("failed to get API key input: %w", err)
	}
	apiKey = strings.TrimSpace(apiKey)
	if err := validateAPIKey(apiKey); err != nil {
		return err
	}
	return nil
}
