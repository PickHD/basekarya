package apperror

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestFrom(t *testing.T) {
	tests := map[string]struct {
		err         error
		wantStatus  int // 0 means internal
		wantMessage string
	}{
		"for the user":   {fmt.Errorf("failed to upload: %w", BadRequest("Format file salah")), http.StatusBadRequest, "Format file salah"},
		"missing record": {fmt.Errorf("find: %w", gorm.ErrRecordNotFound), http.StatusNotFound, "Data tidak ditemukan"},
		"duplicate":      {&mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'x' for key 'nik'"}, http.StatusConflict, "Data yang sama sudah ada"},
		"still used":     {&mysql.MySQLError{Number: 1451}, http.StatusConflict, "Data masih dipakai, jadi tidak bisa dihapus"},
		"other database": {&mysql.MySQLError{Number: 1054, Message: "Unknown column"}, 0, ""},
		"internal":       {errors.New("connection refused"), 0, ""},
		"nil":            {nil, 0, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := From(tt.err)
			if tt.wantStatus == 0 {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.wantStatus, got.Status)
			assert.Equal(t, tt.wantMessage, got.Message)
		})
	}
}

func TestWith_KeepsTheKind(t *testing.T) {
	locked := Unprocessable("Payroll tidak bisa dihapus")

	err := locked.With("Payroll %d sudah dibayar", 7)

	require.ErrorIs(t, err, locked)
	assert.Equal(t, http.StatusUnprocessableEntity, err.Status)
	assert.Equal(t, "Payroll 7 sudah dibayar", err.Error())
}

func TestIfMissing_KeepsOtherErrors(t *testing.T) {
	down := errors.New("db down")

	assert.Equal(t, down, IfMissing(down, "Karyawan tidak ditemukan"))
	assert.Equal(t, "Karyawan tidak ditemukan 100%", From(IfMissing(gorm.ErrRecordNotFound, "Karyawan tidak ditemukan 100%")).Message)
}

func TestIfDuplicate(t *testing.T) {
	down := errors.New("db down")

	assert.Equal(t, down, IfDuplicate(down, "NIK sudah dipakai"))
	assert.EqualError(t, IfDuplicate(&mysql.MySQLError{Number: 1062}, "NIK sudah dipakai"), "NIK sudah dipakai")
}

func TestPrefix(t *testing.T) {
	missing := Unprocessable("Tarif belum diatur")

	err := Prefix("Siti", fmt.Errorf("calculate: %w", missing))
	require.ErrorIs(t, err, missing)
	assert.Equal(t, "Siti: Tarif belum diatur", From(err).Message)

	assert.Nil(t, From(Prefix("Siti", errors.New("db down"))))
}
