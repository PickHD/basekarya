package response

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"basekarya-backend/pkg/apperror"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type testResp struct {
	Foo string `json:"foo"`
}

func TestNewResponses_Success(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	data := testResp{Foo: "bar"}
	meta := NewMetaOffset(1, 10, 100)

	err := NewResponses(ctx, 200, "ok", data, nil, meta)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp baseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Message != "ok" {
		t.Errorf("expected message 'ok', got %s", resp.Message)
	}
	if resp.Error != nil {
		t.Errorf("expected nil error, got %v", resp.Error)
	}
	if resp.Meta == nil {
		t.Error("expected meta to be set")
	}
}

func respond(t *testing.T, status int, message string, err error) (int, baseResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	ctx := echo.New().NewContext(httptest.NewRequest("GET", "/", nil), rec)
	if apiErr := NewResponses[any](ctx, status, message, nil, err, NewMetaOffset(1, 10, 100)); apiErr != nil {
		t.Fatalf("unexpected error: %v", apiErr)
	}
	var resp baseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Meta != nil {
		t.Errorf("expected nil meta for error status, got %v", resp.Meta)
	}
	return rec.Code, resp
}

func TestNewResponses_Errors(t *testing.T) {
	const hidden = "Terjadi gangguan di server. Coba lagi nanti."
	internal := errors.New("dial tcp 10.0.0.5:3306: connection refused")
	tests := map[string]struct {
		status      int
		message     string
		err         error
		wantStatus  int
		wantMessage string
		wantError   any
	}{
		"internal error stays hidden":        {500, internal.Error(), internal, 500, hidden, hidden},
		"error for the user sets the status": {500, "login failed", apperror.Unauthorized("Username atau password salah"), 401, "Username atau password salah", "Username atau password salah"},
		"wrapped error for the user":         {500, "failed", fmt.Errorf("upload: %w", apperror.BadRequest("Format file salah")), 400, "Format file salah", "Format file salah"},
		"missing record":                     {500, "failed", gorm.ErrRecordNotFound, 404, "Data tidak ditemukan", "Data tidak ditemukan"},
		"the handler knows better":           {404, "Payroll tidak ditemukan", gorm.ErrRecordNotFound, 404, "Payroll tidak ditemukan", "record not found"},
		"message without an error":           {403, "Tidak punya akses", nil, 403, "Tidak punya akses", nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, resp := respond(t, tt.status, tt.message, tt.err)
			if status != tt.wantStatus || resp.Message != tt.wantMessage || resp.Error != tt.wantError {
				t.Errorf("got %d %q %v, want %d %q %v", status, resp.Message, resp.Error, tt.wantStatus, tt.wantMessage, tt.wantError)
			}
		})
	}
}

func TestHandleHTTPError(t *testing.T) {
	tests := map[string]struct {
		err         error
		wantStatus  int
		wantMessage string
	}{
		"unknown route": {echo.ErrNotFound, 404, "Halaman atau data tidak ditemukan"},
		"file too big":  {echo.ErrStatusRequestEntityTooLarge, 413, "File terlalu besar"},
		"no text":       {echo.ErrTeapot, 418, "Permintaan tidak valid"},
		"panic":         {errors.New("nil pointer"), 500, "Terjadi gangguan di server. Coba lagi nanti."},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			HandleHTTPError(tt.err, echo.New().NewContext(httptest.NewRequest("GET", "/", nil), rec))

			var resp baseResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to unmarshal: %v", err)
			}
			if rec.Code != tt.wantStatus || resp.Message != tt.wantMessage {
				t.Errorf("got %d %q, want %d %q", rec.Code, resp.Message, tt.wantStatus, tt.wantMessage)
			}
		})
	}
}

func TestNewResponses_HTTPError(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	httpErr := echo.NewHTTPError(404, "not found")

	if apiErr := NewResponses[testResp](ctx, 404, "fail", testResp{}, httpErr, nil); apiErr != nil {
		t.Fatalf("unexpected error: %v", apiErr)
	}

	var resp baseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Error != "not found" {
		t.Errorf("expected 'not found', got %v", resp.Error)
	}
}

func TestNewMetaOffset(t *testing.T) {
	meta := NewMetaOffset(1, 10, 95)

	if meta.Page != 1 {
		t.Errorf("expected Page 1, got %d", meta.Page)
	}
	if meta.Limit != 10 {
		t.Errorf("expected Limit 10, got %d", meta.Limit)
	}
	if meta.TotalPage != 10 {
		t.Errorf("expected TotalPage 10, got %d", meta.TotalPage)
	}
	if meta.TotalData != 95 {
		t.Errorf("expected TotalData 95, got %d", meta.TotalData)
	}
}

func TestNewMetaOffset_EvenDivision(t *testing.T) {
	meta := NewMetaOffset(1, 10, 100)

	if meta.TotalPage != 10 {
		t.Errorf("expected TotalPage 10, got %d", meta.TotalPage)
	}
}

func TestNewMetaOffset_ZeroData(t *testing.T) {
	meta := NewMetaOffset(1, 10, 0)

	if meta.TotalPage != 0 {
		t.Errorf("expected TotalPage 0, got %d", meta.TotalPage)
	}
	if meta.TotalData != 0 {
		t.Errorf("expected TotalData 0, got %d", meta.TotalData)
	}
}

func TestNewMetaCursor_HasNextFalse(t *testing.T) {
	meta := NewMetaCursor(10, false, nil)

	if meta.Limit != 10 {
		t.Errorf("expected Limit 10, got %d", meta.Limit)
	}
	if meta.HasNext != false {
		t.Errorf("expected HasNext false, got %v", meta.HasNext)
	}
	if meta.NextCursor != "" {
		t.Errorf("expected empty NextCursor, got %s", meta.NextCursor)
	}
}

func TestNewMetaCursor_HasNextTrue(t *testing.T) {
	cursorData := Cursor{ID: 42, SortValue: time.Now()}

	meta := NewMetaCursor(10, true, cursorData)

	if meta.HasNext != true {
		t.Errorf("expected HasNext true, got %v", meta.HasNext)
	}
	if meta.NextCursor == "" {
		t.Error("expected non-empty NextCursor")
	}

	decoded, err := base64.StdEncoding.DecodeString(meta.NextCursor)
	if err != nil {
		t.Fatalf("failed to decode cursor: %v", err)
	}
	var result Cursor
	if err := json.Unmarshal(decoded, &result); err != nil {
		t.Fatalf("failed to unmarshal cursor: %v", err)
	}
	if result.ID != 42 {
		t.Errorf("expected cursor ID 42, got %d", result.ID)
	}
}

func TestDecodeCursor_Valid(t *testing.T) {
	original := Cursor{ID: 99, SortValue: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	b, _ := json.Marshal(original)
	encoded := base64.StdEncoding.EncodeToString(b)

	var result Cursor
	if err := DecodeCursor(encoded, &result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != 99 {
		t.Errorf("expected ID 99, got %d", result.ID)
	}
}

func TestDecodeCursor_Empty(t *testing.T) {
	var result Cursor
	if err := DecodeCursor("", &result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != 0 {
		t.Errorf("expected zero Cursor, got %+v", result)
	}
}
