package api

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/ratelimit"
)

// uploadPathPrefix is the public path under which attachments are served.
const uploadPathPrefix = "/api/v1/uploads/"

// uploadNamePattern matches exactly the file names this server hands out:
// an `img_` prefix followed by 24 hex characters (the shape produced by
// id.New) and a PNG/JPEG extension. Anything else — path separators, other
// extensions, hand-written names — is rejected, which doubles as the guard
// against directory traversal when serving a file back.
var uploadNamePattern = regexp.MustCompile(`^img_[0-9a-f]{24}\.(png|jpg|jpeg)$`)

// allowedImageExt sniffs the leading bytes of an upload and returns the
// canonical extension, or "" when the payload is not a PNG or JPEG. Content is
// validated by its actual magic bytes rather than by a client-supplied name or
// MIME type. SVG is deliberately not accepted: its markup can carry scripts.
func allowedImageExt(head []byte) string {
	switch http.DetectContentType(head) {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	}
	return ""
}

// isOwnedImageURL reports whether content is a URL this server produced for an
// uploaded attachment. It stops a message from carrying an arbitrary remote
// image (or any other link) as its body.
func isOwnedImageURL(content string) bool {
	name, ok := strings.CutPrefix(content, uploadPathPrefix)
	return ok && uploadNamePattern.MatchString(name)
}

// handleUpload accepts one image attachment from a visitor or an agent and
// stores it on disk. The visitor token and the agent JWT are both accepted
// because either side of a chat may send a picture.
func (a *API) handleUpload(w http.ResponseWriter, r *http.Request) {
	// Throttle uploads per client IP. The endpoint is reachable by any visitor
	// token (visitor sessions are free to open) and every accepted file is
	// written to disk and kept forever, so without a limit a caller could fill
	// the attachment directory and exhaust the disk.
	if !a.uploadLimiter.Allow(ratelimit.ClientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many uploads, please try again later")
		return
	}
	claims, err := a.tokens.Parse(bearerToken(r))
	if err != nil || (claims.Role != model.RoleVisitor && claims.Role != model.RoleAgent) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "a valid visitor or agent token is required")
		return
	}
	// Single sign-on: an agent token that a newer login has superseded may no
	// longer upload, mirroring the console endpoints.
	if claims.Role == model.RoleAgent && !a.svc.SessionValid(claims.Subject, claims.ID) {
		writeError(w, http.StatusUnauthorized, "session_superseded", "this account signed in somewhere else")
		return
	}
	// Attachments are a per-site switch. The widget keeps its attach button
	// either way; while an operator has the feature off this refusal is how the
	// visitor learns uploads are unavailable.
	if !a.uploadEnabled(r, claims.Role, claims.Subject) {
		writeError(w, http.StatusForbidden, "upload_disabled", "file uploads are switched off for this site")
		return
	}

	// Cap the request body a little above the file limit so the multipart
	// envelope itself is not what trips the check.
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxUploadBytes+8<<10)
	file, _, err := r.FormFile("file")
	if err != nil {
		// Reading the multipart envelope trips the body cap before the file
		// itself is reachable, so surface that as "too large" rather than a
		// generic bad request.
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large", "image exceeds the upload size limit")
			return
		}
		writeError(w, http.StatusBadRequest, "bad_upload", "an image file is required")
		return
	}
	defer file.Close()

	// Read one byte past the cap so an oversized file is detected instead of
	// being silently truncated.
	data, err := io.ReadAll(io.LimitReader(file, a.cfg.MaxUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_upload", "could not read the image")
		return
	}
	if int64(len(data)) > a.cfg.MaxUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "image exceeds the upload size limit")
		return
	}

	ext := allowedImageExt(data)
	if ext == "" {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_type", "only PNG and JPEG images are allowed")
		return
	}

	if err := os.MkdirAll(a.cfg.UploadDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", "could not store the image")
		return
	}
	name := id.New("img") + ext
	if err := os.WriteFile(filepath.Join(a.cfg.UploadDir, name), data, 0o644); err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", "could not store the image")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"url":         uploadPathPrefix + name,
		"contentType": model.ContentImage,
		"size":        len(data),
	})
}

// handleServeUpload streams an attachment back. Names are unguessable, so the
// file is world-readable without a token: the widget on a third-party site has
// to be able to render it in a plain <img> tag.
func (a *API) handleServeUpload(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !uploadNamePattern.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	// Attachments are immutable once stored, so they can be cached hard.
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, filepath.Join(a.cfg.UploadDir, name))
}
