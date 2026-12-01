package main

import (
	"fmt"
	"strings"
)

// The consumer defines the small interface it needs.
type Notifier interface {
	Notify(to, msg string) error
}

// EmailClient is a concrete type with more methods than any one caller needs.
type EmailClient struct {
	From string
	sent int
}

// NewEmailClient returns the struct, not an interface.
func NewEmailClient(from string) *EmailClient { return &EmailClient{From: from} }

func (e *EmailClient) Notify(to, msg string) error {
	e.sent++
	fmt.Printf("email %s -> %s: %s\n", e.From, to, msg)
	return nil
}

func (e *EmailClient) Sent() int { return e.sent }

// SignupService accepts the interface.
type SignupService struct {
	n Notifier
}

func (s SignupService) Register(email string) error {
	if !strings.Contains(email, "@") {
		return fmt.Errorf("bad email %q", email)
	}
	return s.n.Notify(email, "welcome to shorty")
}

// fakeNotifier is all a test needs.
type fakeNotifier struct{ got []string }

func (f *fakeNotifier) Notify(to, msg string) error {
	f.got = append(f.got, to)
	return nil
}

func main() {
	email := NewEmailClient("noreply@example.com")
	svc := SignupService{n: email}
	_ = svc.Register("asha@example.com")
	fmt.Println("sent:", email.Sent())

	fake := &fakeNotifier{}
	svc = SignupService{n: fake}
	_ = svc.Register("ravi@example.com")
	fmt.Println(svc.Register("not-an-email"))
	fmt.Println("fake got:", fake.got)
}
