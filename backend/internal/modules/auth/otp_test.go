package auth

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const otpEmail = "siti@example.com"

type sentMail struct{ to, code, body string }

type otpFixture struct {
	svc   Service
	redis *miniredis.Miniredis
	users *mockUserProvider
	mails chan sentMail
}

func newOTPFixture(t *testing.T) otpFixture {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	f := otpFixture{redis: server, users: new(mockUserProvider), mails: make(chan sentMail, 20)}
	hasher := new(testutil.MockHasher)
	hasher.On("HashPassword", mock.Anything).Return("new-hash", nil)
	mailer := new(testutil.MockEmailProvider)
	digits := regexp.MustCompile(`<strong>(\d{6})</strong>`)
	mailer.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		f.mails <- sentMail{args.String(0), digits.FindStringSubmatch(args.String(2))[1], args.String(2)}
	})
	f.svc = NewService(f.users, hasher, nil, &infrastructure.RedisClientProvider{Client: client}, mailer, nil, nil, nil)
	return f
}

func (f otpFixture) withAccount(email string, active bool) otpFixture {
	return f.withUser(&user.User{ID: 7, Username: "siti_x1y2z3", IsActive: active, Employee: &user.Employee{Email: email}})
}

func (f otpFixture) withUser(u *user.User) otpFixture {
	f.users.On("FindByEmail", mock.Anything, mock.Anything).Return(u, nil)
	f.users.On("UpdatePassword", mock.Anything, u.ID, "new-hash").Return(nil)
	return f
}

func (f otpFixture) request(email string) error {
	return f.svc.SendOrResendOTP(context.Background(), &SendOrResendOTPRequest{Email: email})
}

func (f otpFixture) requestCode(t *testing.T) string {
	t.Helper()
	require.NoError(t, f.request(otpEmail))
	return f.mail(t).code
}

func (f otpFixture) mail(t *testing.T) sentMail {
	t.Helper()
	select {
	case m := <-f.mails:
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("no OTP email was sent")
		return sentMail{}
	}
}

func (f otpFixture) requireNoMail(t *testing.T) {
	t.Helper()
	select {
	case m := <-f.mails:
		t.Fatalf("unexpected OTP email to %s", m.to)
	case <-time.After(50 * time.Millisecond):
	}
}

func (f otpFixture) verify(t *testing.T, email, code string) bool {
	t.Helper()
	resp, err := f.svc.VerifyOTP(context.Background(), &VerifyOTPRequest{Email: email, Code: code})
	require.NoError(t, err)
	return resp.IsValid
}

func (f otpFixture) reset(email, code string) error {
	return f.svc.ResetPassword(context.Background(), &ResetPasswordRequest{Email: email, Code: code, Password: "new-password"})
}

// wrongCodes returns codes that differ from the right one.
func wrongCodes(code string, n int) []string {
	wrong := make([]string, n)
	for i := range wrong {
		wrong[i] = string('0'+(code[0]-'0'+byte(i)%9+1)%10) + code[1:]
	}
	return wrong
}

func TestOTP_VerifyThenReset(t *testing.T) {
	f := newOTPFixture(t).withAccount(otpEmail, true)
	code := f.requestCode(t)

	assert.True(t, f.verify(t, " Siti@Example.com ", code), "case and spaces do not matter")
	require.NoError(t, f.reset(otpEmail, code))
	f.users.AssertCalled(t, "UpdatePassword", mock.Anything, uint(7), "new-hash")

	require.Error(t, f.reset(otpEmail, code), "a code works once")
	f.users.AssertNumberOfCalls(t, "UpdatePassword", 1)
}

// Company admins have no employee record.
func TestOTP_CompanyAdmin(t *testing.T) {
	email := otpEmail
	f := newOTPFixture(t).withUser(&user.User{ID: 9, Username: "siti_x1y2z3", IsActive: true, Email: &email})

	require.NoError(t, f.request(otpEmail))
	mail := f.mail(t)
	assert.Equal(t, otpEmail, mail.to)

	require.NoError(t, f.reset(otpEmail, mail.code))
	f.users.AssertCalled(t, "UpdatePassword", mock.Anything, uint(9), "new-hash")
}

func TestOTP_MailContent(t *testing.T) {
	email := otpEmail
	tests := map[string]struct {
		account  user.User
		greeting string
	}{
		"employee": {
			user.User{Employee: &user.Employee{FullName: "Siti <b>Aminah</b>", Email: otpEmail}},
			"Halo Siti &lt;b&gt;Aminah&lt;/b&gt;,",
		},
		// company admins have no name on record
		"company admin": {user.User{Email: &email}, "Halo siti_x1y2z3,"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tt.account.ID, tt.account.Username, tt.account.IsActive = 7, "siti_x1y2z3", true
			f := newOTPFixture(t).withUser(&tt.account)

			require.NoError(t, f.request(otpEmail))
			body := f.mail(t).body

			assert.Contains(t, body, tt.greeting)
			assert.Regexp(t, `Username</td><td[^>]*>siti_x1y2z3</td>`, body, "generated, and needed to sign in")
			assert.Regexp(t, `Kode OTP</td><td[^>]*><strong>\d{6}</strong></td>`, body)
			assert.Contains(t, body, "berlaku selama 5 menit")
		})
	}
}

func TestOTP_AccountDeactivatedAfterTheRequest(t *testing.T) {
	account := &user.User{ID: 7, IsActive: true, Employee: &user.Employee{Email: otpEmail}}
	f := newOTPFixture(t).withUser(account)
	code := f.requestCode(t)

	account.IsActive = false

	require.Error(t, f.reset(otpEmail, code))
	f.users.AssertNotCalled(t, "UpdatePassword", mock.Anything, mock.Anything, mock.Anything)
}

func TestOTP_BelongsToOneEmail(t *testing.T) {
	f := newOTPFixture(t).withAccount(otpEmail, true)
	code := f.requestCode(t)

	assert.False(t, f.verify(t, "budi@example.com", code))
	require.Error(t, f.reset("budi@example.com", code))
	f.users.AssertNotCalled(t, "UpdatePassword", mock.Anything, mock.Anything, mock.Anything)
}

func TestOTP_Expires(t *testing.T) {
	f := newOTPFixture(t).withAccount(otpEmail, true)
	code := f.requestCode(t)

	f.redis.FastForward(5 * time.Minute)

	assert.False(t, f.verify(t, otpEmail, code))
}

func TestOTP_WrongGuessesInvalidateTheCode(t *testing.T) {
	t.Run("four wrong guesses are allowed", func(t *testing.T) {
		f := newOTPFixture(t).withAccount(otpEmail, true)
		code := f.requestCode(t)
		for _, wrong := range wrongCodes(code, 4) {
			require.False(t, f.verify(t, otpEmail, wrong))
		}

		assert.True(t, f.verify(t, otpEmail, code))
		require.NoError(t, f.reset(otpEmail, code), "verifying does not use up the last attempt")
	})

	t.Run("the fifth ends the code", func(t *testing.T) {
		f := newOTPFixture(t).withAccount(otpEmail, true)
		code := f.requestCode(t)
		for _, wrong := range wrongCodes(code, 5) {
			require.False(t, f.verify(t, otpEmail, wrong))
		}

		assert.False(t, f.verify(t, otpEmail, code))
		require.Error(t, f.reset(otpEmail, code))
	})

	t.Run("guesses while resetting count too", func(t *testing.T) {
		f := newOTPFixture(t).withAccount(otpEmail, true)
		code := f.requestCode(t)
		wrong := wrongCodes(code, 5)
		for _, w := range wrong[:3] {
			require.False(t, f.verify(t, otpEmail, w))
		}
		for _, w := range wrong[3:] {
			require.Error(t, f.reset(otpEmail, w))
		}

		require.Error(t, f.reset(otpEmail, code))
	})

	t.Run("a new code starts over", func(t *testing.T) {
		f := newOTPFixture(t).withAccount(otpEmail, true)
		for _, wrong := range wrongCodes(f.requestCode(t), 5) {
			require.False(t, f.verify(t, otpEmail, wrong))
		}
		f.redis.FastForward(time.Minute)

		assert.True(t, f.verify(t, otpEmail, f.requestCode(t)))
	})
}

func TestOTP_RequestLimits(t *testing.T) {
	accounts := map[string]func(otpFixture) otpFixture{
		"registered": func(f otpFixture) otpFixture { return f.withAccount(otpEmail, true) },
		"unknown": func(f otpFixture) otpFixture {
			f.users.On("FindByEmail", mock.Anything, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
			return f
		},
	}
	// both behave the same, so the limits do not reveal who has an account
	for name, setup := range accounts {
		t.Run(name, func(t *testing.T) {
			f := setup(newOTPFixture(t))

			require.NoError(t, f.request(otpEmail))
			require.ErrorIs(t, f.request("SITI@example.com"), ErrTooManyOTPRequests, "within a minute")

			for range 4 {
				f.redis.FastForward(time.Minute)
				require.NoError(t, f.request(otpEmail))
			}
			f.redis.FastForward(time.Minute)
			require.ErrorIs(t, f.request(otpEmail), ErrTooManyOTPRequests, "sixth within an hour")

			f.redis.FastForward(time.Hour)
			require.NoError(t, f.request(otpEmail))
		})
	}
}

func TestOTP_NoMailWithoutAUsableAccount(t *testing.T) {
	t.Run("inactive account", func(t *testing.T) {
		f := newOTPFixture(t).withAccount(otpEmail, false)

		require.NoError(t, f.request(otpEmail))
		f.requireNoMail(t)
	})

	// The database ignores accents, so the lookup finds siti@example.com. The typed address may
	// belong to an attacker.
	t.Run("lookalike address", func(t *testing.T) {
		f := newOTPFixture(t).withAccount(otpEmail, true)

		require.NoError(t, f.request("siti@exämple.com"))
		f.requireNoMail(t)
	})
}

func TestOTP_MailGoesToTheStoredAddress(t *testing.T) {
	f := newOTPFixture(t).withAccount("Siti@Example.com", true)

	require.NoError(t, f.request(otpEmail))

	assert.Equal(t, "Siti@Example.com", f.mail(t).to)
}

func TestOTP_StorageFailuresAreErrors(t *testing.T) {
	f := newOTPFixture(t).withAccount(otpEmail, true)
	f.redis.SetError("redis is down")

	require.Error(t, f.request(otpEmail))
	_, err := f.svc.VerifyOTP(context.Background(), &VerifyOTPRequest{Email: otpEmail, Code: "123456"})
	require.Error(t, err)
	require.Error(t, f.reset(otpEmail, "123456"))

	broken := newOTPFixture(t)
	broken.users.On("FindByEmail", mock.Anything, mock.Anything).Return(nil, errors.New("db down"))
	require.Error(t, broken.request(otpEmail))
}
