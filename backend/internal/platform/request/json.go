// Package request contains safe HTTP request decoding helpers.
package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

// DecodeJSON requires a JSON content type, rejects unknown fields, and rejects
// multiple JSON values in one body.
func DecodeJSON(c fiber.Ctx, destination any) error {
	contentType := c.Get(fiber.HeaderContentType)
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || (mediaType != "application/json" && !strings.HasSuffix(mediaType, "+json")) {
		return apperror.New(fiber.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
	}

	body := c.Body()
	if len(bytes.TrimSpace(body)) == 0 {
		return apperror.BadRequest("Request body is required")
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return apperror.BadRequest("Request body must be valid JSON with only documented fields")
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return apperror.BadRequest("Request body must contain exactly one JSON object")
	}
	return nil
}
