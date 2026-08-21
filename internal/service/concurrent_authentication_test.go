package service

import (
	"sync"
	"testing"
)

func TestConcurrentAuthenticationDoesNotRace(t *testing.T) {
	f := newServiceFixture(t)
	login, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	errs := make(chan error, 24)
	ready.Add(24)
	done.Add(24)
	for index := 0; index < 24; index++ {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			principal, authErr := f.services.Auth.Authenticate(f.ctx, login.Token)
			if authErr == nil && principal.UserID != login.Principal.UserID {
				t.Errorf("principal=%+v", principal)
			}
			errs <- authErr
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	close(errs)
	for authErr := range errs {
		if authErr != nil {
			t.Fatal(authErr)
		}
	}
}
