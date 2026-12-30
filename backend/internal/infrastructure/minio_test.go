package infrastructure

import (
	"net/http"
	"testing"

	"basekarya-backend/pkg/apperror"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateFileType(t *testing.T) {
	require.NoError(t, validateFileType("receipt.pdf", "application/pdf"))
	require.NoError(t, validateFileType("receipt.JPG", ""))

	for name, contentType := range map[string]string{"virus.exe": "image/png", "receipt.png": "text/html", "receipt": ""} {
		t.Run(name, func(t *testing.T) {
			appErr := apperror.From(validateFileType(name, contentType))

			require.NotNil(t, appErr)
			assert.Equal(t, http.StatusBadRequest, appErr.Status)
			assert.Equal(t, "Format file harus JPG, PNG, WEBP, atau PDF", appErr.Message)
		})
	}
}
