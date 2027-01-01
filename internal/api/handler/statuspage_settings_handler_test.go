package handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/service"
)

func newSettingsHandler(t *testing.T) (*StatusPageSettingsHandler, *fake.StatusPageSettingsFake, func()) {
	t.Helper()
	repo := fake.NewStatusPageSettingsFake()
	svc := service.NewStatusPageSettingsService(repo)
	dir := t.TempDir()
	t.Setenv("UPLOADS_DIR", dir)
	return NewStatusPageSettingsHandler(svc), repo, func() { _ = os.RemoveAll(dir) }
}

func multipartBody(t *testing.T, contentType string, payload []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="logo.png"`)
	header.Set("Content-Type", contentType)
	part, err := w.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write(payload)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return body, w.FormDataContentType()
}

func TestUploadLogo_Happy(t *testing.T) {
	h, _, cleanup := newSettingsHandler(t)
	defer cleanup()

	body, ct := multipartBody(t, "image/png", []byte("fake-png-bytes"))
	req := httptest.NewRequest(http.MethodPost, "/?slot=light", body)
	req.Header.Set("Content-Type", ct)
	rec := httptest.NewRecorder()
	h.UploadLogo(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "/static/uploads/statuspage/light-")
}

func TestUploadLogo_UnknownSlot422(t *testing.T) {
	h, _, cleanup := newSettingsHandler(t)
	defer cleanup()

	body, ct := multipartBody(t, "image/png", []byte("bytes"))
	req := httptest.NewRequest(http.MethodPost, "/?slot=cover", body)
	req.Header.Set("Content-Type", ct)
	rec := httptest.NewRecorder()
	h.UploadLogo(rec, req)
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.Contains(t, rec.Body.String(), "UNKNOWN_SLOT")
}

func TestUploadLogo_InvalidMime422(t *testing.T) {
	h, _, cleanup := newSettingsHandler(t)
	defer cleanup()

	body, ct := multipartBody(t, "application/pdf", []byte("PDF"))
	req := httptest.NewRequest(http.MethodPost, "/?slot=light", body)
	req.Header.Set("Content-Type", ct)
	rec := httptest.NewRecorder()
	h.UploadLogo(rec, req)
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.Contains(t, rec.Body.String(), "LOGO_INVALID_MIME")
}

func TestUploadLogo_TooLarge422(t *testing.T) {
	h, _, cleanup := newSettingsHandler(t)
	defer cleanup()

	big := bytes.Repeat([]byte("A"), maxLogoBytes+10)
	body, ct := multipartBody(t, "image/png", big)
	req := httptest.NewRequest(http.MethodPost, "/?slot=light", body)
	req.Header.Set("Content-Type", ct)
	rec := httptest.NewRecorder()
	h.UploadLogo(rec, req)
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.Contains(t, rec.Body.String(), "LOGO_TOO_LARGE")
}

func TestDeleteLogo_ClearsColumnAnd204(t *testing.T) {
	h, _, cleanup := newSettingsHandler(t)
	defer cleanup()

	// First upload one.
	body, ct := multipartBody(t, "image/png", []byte("png"))
	upReq := httptest.NewRequest(http.MethodPost, "/?slot=light", body)
	upReq.Header.Set("Content-Type", ct)
	upRec := httptest.NewRecorder()
	h.UploadLogo(upRec, upReq)
	require.Equal(t, http.StatusOK, upRec.Code)

	// Delete it.
	delReq := httptest.NewRequest(http.MethodDelete, "/?slot=light", nil)
	delRec := httptest.NewRecorder()
	h.DeleteLogo(delRec, delReq)
	require.Equal(t, http.StatusNoContent, delRec.Code)

	// Second delete on the same empty slot → 404.
	delReq2 := httptest.NewRequest(http.MethodDelete, "/?slot=light", nil)
	delRec2 := httptest.NewRecorder()
	h.DeleteLogo(delRec2, delReq2)
	require.Equal(t, http.StatusNotFound, delRec2.Code)

	// The directory should be empty (or only contain other slots).
	uploadDirPath := filepath.Join(os.Getenv("UPLOADS_DIR"), "statuspage")
	entries, _ := os.ReadDir(uploadDirPath)
	for _, e := range entries {
		assert.False(t, strings.HasPrefix(e.Name(), "light-"), "stray file %s", e.Name())
	}
}

func TestWithUploadedLogos(t *testing.T) {
	h, repo, cleanup := newSettingsHandler(t)
	defer cleanup()
	body, ct := multipartBody(t, "image/svg+xml", []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"))
	up := httptest.NewRequest(http.MethodPost, "/?slot=light", body)
	up.Header.Set("Content-Type", ct)
	upRec := httptest.NewRecorder()
	h.UploadLogo(upRec, up)
	require.Equal(t, http.StatusOK, upRec.Code)
	settings, err := repo.Get(up.Context())
	require.NoError(t, err)

	// A file that is not a logo must stay out of reach.
	require.NoError(t, os.WriteFile(filepath.Join(os.Getenv("UPLOADS_DIR"), "statuspage", "notes.txt"), []byte("private"), 0o600))

	srv := WithUploadedLogos(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	missing := logoURLPrefix + "light-01ARZ3NDEKTSV4RRFFQ69G5FAV.png"
	tests := []struct {
		name, method, path string
		want               int
	}{
		{"uploaded logo", http.MethodGet, settings.LogoURLLight, http.StatusOK},
		{"head", http.MethodHead, settings.LogoURLLight, http.StatusOK},
		{"write", http.MethodPost, settings.LogoURLLight, http.StatusMethodNotAllowed},
		{"missing logo", http.MethodGet, missing, http.StatusNotFound},
		{"directory", http.MethodGet, logoURLPrefix, http.StatusNotFound},
		{"other file", http.MethodGet, logoURLPrefix + "notes.txt", http.StatusNotFound},
		{"traversal", http.MethodGet, logoURLPrefix + "../statuspage/notes.txt", http.StatusNotFound},
		{"anything else", http.MethodGet, "/monitors", http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", nil)
			req.URL.Path = tt.path
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			require.Equal(t, tt.want, rec.Code)
			if tt.want == http.StatusOK {
				assert.Equal(t, "image/svg+xml", rec.Header().Get("Content-Type"))
				assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "sandbox")
				assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			}
		})
	}
}
