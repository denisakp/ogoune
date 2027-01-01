// Package handler — status page logo upload.
package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/oklog/ulid/v2"

	"github.com/denisakp/ogoune/internal/api/response"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/service"
)

const maxLogoBytes = 500 * 1024 // 500 KB per spec 060 contract

// logoURLPrefix is the public address of uploaded logos. It is stored in the
// database with each logo, so it must not change.
const logoURLPrefix = "/static/uploads/statuspage/"

// logoFileName matches the names UploadLogo generates, and nothing else.
var logoFileName = regexp.MustCompile(`^(light|dark|favicon)-[0-9A-Z]{26}\.(png|jpg|svg|webp)$`)

// allowedLogoMimes is the closed set of accepted MIME types for logo uploads.
var allowedLogoMimes = map[string]string{
	"image/png":     ".png",
	"image/jpeg":    ".jpg",
	"image/svg+xml": ".svg",
	"image/webp":    ".webp",
}

// UploadLogo — POST /api/settings/statuspage/logo?slot={light|dark|favicon}.
// multipart/form-data with a "file" part.
func (h *StatusPageSettingsHandler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	slot := r.URL.Query().Get("slot")
	if err := service.ValidateLogoSlot(slot); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, "UNKNOWN_SLOT: "+err.Error())
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxLogoBytes+1024)
	if err := r.ParseMultipartForm(maxLogoBytes + 1024); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, "LOGO_TOO_LARGE: "+err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "missing 'file' part")
		return
	}
	defer file.Close()

	if header.Size > maxLogoBytes {
		response.Error(w, http.StatusUnprocessableEntity, "LOGO_TOO_LARGE: exceeds 500 KB")
		return
	}

	mime := header.Header.Get("Content-Type")
	ext, ok := allowedLogoMimes[mime]
	if !ok {
		response.Error(w, http.StatusUnprocessableEntity, "LOGO_INVALID_MIME: "+mime)
		return
	}

	dir := uploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create upload dir")
		return
	}
	filename := fmt.Sprintf("%s-%s%s", slot, ulid.Make().String(), ext)
	abs := filepath.Join(dir, filename)
	out, err := os.Create(abs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to write upload")
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to copy upload")
		return
	}

	url := logoURLPrefix + filename
	updated, err := h.service.SetLogoURL(r.Context(), slot, url)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to persist logo URL")
		return
	}
	response.JSON(w, http.StatusOK, toSettingsResponse(updated))
}

// DeleteLogo — DELETE /api/settings/statuspage/logo?slot=...
func (h *StatusPageSettingsHandler) DeleteLogo(w http.ResponseWriter, r *http.Request) {
	slot := r.URL.Query().Get("slot")
	if err := service.ValidateLogoSlot(slot); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, "UNKNOWN_SLOT: "+err.Error())
		return
	}

	existing, err := h.service.GetSettings(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to load settings")
		return
	}
	current := readLogoSlot(existing, slot)
	if current == "" {
		response.Error(w, http.StatusNotFound, "slot is empty")
		return
	}

	// Best-effort delete of the on-disk asset; never block on this.
	if file := localPathFromURL(current); file != "" {
		_ = os.Remove(file)
	}

	if _, err := h.service.ClearLogo(r.Context(), slot); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to clear logo")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readLogoSlot(s *domain.StatusPageSettings, slot string) string {
	if s == nil {
		return ""
	}
	switch slot {
	case "light":
		return s.LogoURLLight
	case "dark":
		return s.LogoURLDark
	case "favicon":
		return s.FaviconURL
	}
	return ""
}

func localPathFromURL(url string) string {
	name, ok := strings.CutPrefix(url, logoURLPrefix)
	if !ok || !logoFileName.MatchString(name) {
		return ""
	}
	return filepath.Join(uploadDir(), name)
}

// uploadDir is where logos are stored. It is separate from STATIC_DIR, which
// is part of the image (or of the frontend build) and replaced on upgrade.
func uploadDir() string {
	root := os.Getenv("UPLOADS_DIR")
	if root == "" {
		root = "uploads"
	}
	return filepath.Join(root, "statuspage")
}

// WithUploadedLogos serves uploaded logos and passes every other request to
// next. It wraps the whole server so that a custom status page domain, which
// has its own routing, serves them too.
func WithUploadedLogos(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, logoURLPrefix) {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		path := localPathFromURL(r.URL.Path)
		if path == "" {
			http.NotFound(w, r)
			return
		}
		file, err := os.Open(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		// An SVG opened directly is a document on this origin: forbid scripts.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; sandbox")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Every upload gets a new name.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	})
}
