package service

import (
	"context"
	"testing"
)

func TestCancelledLogoutLeavesSessionUsable(t *testing.T) {
	f := newServiceFixture(t)
	login, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(f.as(login.Principal))
	cancel()
	if err := f.services.Auth.Logout(ctx, login.Principal); err == nil {
		t.Fatal("cancelled logout succeeded")
	}
	if _, err := f.services.Auth.Authenticate(f.ctx, login.Token); err != nil {
		t.Fatalf("session changed after cancelled logout: %v", err)
	}
}
