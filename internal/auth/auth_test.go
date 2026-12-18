package auth

import (
	"github.com/google/uuid"
	"net/http"
	"testing"
	"time"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "correct-horse"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	match, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash returned error: %v", err)
	}
	if !match {
		t.Errorf("expected password to match its own hash")
	}
}

func TestCheckPasswordHashWrongPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	match, err := CheckPasswordHash("wrong-donkey", hash)
	// expect: err == nil  (a wrong password is not an error)
	// expect: match == false
	if err != nil {
		t.Fatalf("CheckPasswordHash returned error: %v", err)
	}
	if match {
		t.Errorf("expected password to not match")
	}
}

func TestCheckPasswordHashInvalidHash(t *testing.T) {
	_, err := CheckPasswordHash("anything", "unset")
	// expect: err != nil  (t.Errorf if it's nil)
	if err == nil {
		t.Errorf("Expected error, but received nil")
	}
}

// ---------- JWTs ----------

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token, err := MakeJWT(userID, secret, time.Hour)
	// expect: err == nil  (t.Fatalf — no point continuing without a token)
	if err != nil {
		t.Fatalf("MakeJWT returned error: %v", err)
	}

	gotID, err := ValidateJWT(token, secret)
	// expect: err == nil
	if err != nil {
		t.Fatalf("ValidateJWT returned error: %v", err)
	}
	// expect: gotID == userID
	if gotID != userID {
		t.Errorf("Got %v, want %v", gotID, userID)
	}
}

func TestValidateJWTWrongSecret(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "right-secret", time.Hour)
	// expect: err == nil  (t.Fatalf)
	if err != nil {
		t.Fatalf("MakeJWT returned error: %v", err)
	}

	_, err = ValidateJWT(token, "wrong-secret")
	// expect: err != nil
	if err == nil {
		t.Errorf("expected error for wrong secret, got nil")

	}
}

func TestValidateJWTExpired(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "test-secret", -time.Minute)
	// expect: err == nil  (making it is fine; it's born expired)
	if err != nil {
		t.Fatalf("MakeJWT returned error: %v", err)
	}

	_, err = ValidateJWT(token, "test-secret")
	// expect: err != nil
	if err == nil {
		t.Errorf("Expected error on ValidateJWT return for expired token")
	}
}

func TestValidateJWTGarbage(t *testing.T) {
	_, err := ValidateJWT("not-a-token", "test-secret")
	// expect: err != nil
	if err == nil {
		t.Errorf("Expected error on ValidateJWT return for garbage token")
	}
}

//----------------BearerToken-----------------

func TestGetBearerToken(t *testing.T) {
	tests := map[string]struct {
		header  string
		want    string
		wantErr bool
	}{
		"valid": {
			header: "Bearer abc123",
			want:   "abc123",
		},
		"valid with extra whitespace": {
			header: "Bearer   abc123  ",
			want:   "abc123",
		},
		"missing header": {
			header:  "",
			wantErr: true,
		},
		"no bearer scheme": {
			header:  "abc123",
			wantErr: true,
		},
		"wrong scheme": {
			header:  "Basic abc123",
			wantErr: true,
		},
		"scheme only": {
			header:  "Bearer",
			wantErr: true,
		}}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := http.Header{}
			if tc.header != "" {
				h.Set("Authorization", tc.header)
			}

			got, err := GetBearerToken(h)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
