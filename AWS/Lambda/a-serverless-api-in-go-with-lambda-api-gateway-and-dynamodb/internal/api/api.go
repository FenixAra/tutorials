// Package api turns API Gateway HTTP API (payload 2.0) events into shorty calls.
package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/fenixara/shorty-lambda/internal/shortcode"
	"github.com/fenixara/shorty-lambda/internal/store"
)

// Links is what the handler needs from the store.
type Links interface {
	Create(ctx context.Context, code, url string, now time.Time) (store.Link, error)
	Get(ctx context.Context, code string) (store.Link, error)
	Resolve(ctx context.Context, code string) (string, error)
	Delete(ctx context.Context, code string) error
}

type Handler struct {
	Links   Links
	BaseURL string // BASE_URL; empty means "use the domain of the request"
	Log     *slog.Logger
	Now     func() time.Time
}

type Request = events.APIGatewayV2HTTPRequest
type Response = events.APIGatewayV2HTTPResponse

type createLinkRequest struct {
	URL  string `json:"url"`
	Code string `json:"code,omitempty"`
}

type linkResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	ShortURL  string    `json:"short_url"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
}

// Handle is the Lambda entry point. RouteKey is the route that matched in
// API Gateway, e.g. "GET /links/{code}", so we don't parse paths ourselves.
func (h *Handler) Handle(ctx context.Context, req Request) (Response, error) {
	code := req.PathParameters["code"]
	switch req.RouteKey {
	case "GET /healthz":
		return jsonResp(http.StatusOK, map[string]string{"status": "ok"}), nil
	case "POST /links":
		return h.create(ctx, req), nil
	case "GET /links/{code}":
		l, err := h.Links.Get(ctx, code)
		if err != nil {
			return h.fail(ctx, err), nil
		}
		return jsonResp(http.StatusOK, h.toResponse(req, l)), nil
	case "DELETE /links/{code}":
		if err := h.Links.Delete(ctx, code); err != nil {
			return h.fail(ctx, err), nil
		}
		return Response{StatusCode: http.StatusNoContent}, nil
	case "GET /{code}":
		target, err := h.Links.Resolve(ctx, code)
		if err != nil {
			return h.fail(ctx, err), nil
		}
		return Response{StatusCode: http.StatusFound, Headers: map[string]string{
			"Location":      target,
			"Cache-Control": "private, max-age=0",
		}}, nil
	}
	return errResp(http.StatusNotFound, "no such route"), nil
}

func (h *Handler) create(ctx context.Context, req Request) Response {
	body := req.Body
	if req.IsBase64Encoded {
		b, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return errResp(http.StatusBadRequest, "invalid base64 body")
		}
		body = string(b)
	}
	if len(body) > 8<<10 {
		return errResp(http.StatusRequestEntityTooLarge, "body too large")
	}
	dec := json.NewDecoder(strings.NewReader(body))
	dec.DisallowUnknownFields()
	var in createLinkRequest
	if err := dec.Decode(&in); err != nil {
		return errResp(http.StatusBadRequest, "invalid JSON body: "+err.Error())
	}
	if !validURL(in.URL) {
		return errResp(http.StatusUnprocessableEntity, "url must be an absolute http or https URL of at most 2048 characters")
	}
	now := h.Now()
	if in.Code != "" {
		if err := shortcode.Validate(in.Code); err != nil {
			return errResp(http.StatusUnprocessableEntity, err.Error())
		}
		l, err := h.Links.Create(ctx, in.Code, in.URL, now)
		if err != nil {
			return h.fail(ctx, err)
		}
		return h.created(req, l)
	}
	for range 3 { // a random 7 char code almost never collides
		c, err := shortcode.Random(shortcode.DefaultLength)
		if err != nil {
			return h.fail(ctx, err)
		}
		l, err := h.Links.Create(ctx, c, in.URL, now)
		if errors.Is(err, store.ErrCodeTaken) {
			continue
		}
		if err != nil {
			return h.fail(ctx, err)
		}
		return h.created(req, l)
	}
	return errResp(http.StatusInternalServerError, "no free code")
}

func (h *Handler) created(req Request, l store.Link) Response {
	r := jsonResp(http.StatusCreated, h.toResponse(req, l))
	r.Headers["Location"] = "/links/" + l.Code
	return r
}

func (h *Handler) toResponse(req Request, l store.Link) linkResponse {
	base := h.BaseURL
	if base == "" {
		base = "https://" + req.RequestContext.DomainName
	}
	return linkResponse{
		Code: l.Code, URL: l.URL, Clicks: l.Clicks, CreatedAt: l.CreatedAt,
		ShortURL: strings.TrimRight(base, "/") + "/" + l.Code,
	}
}

func (h *Handler) fail(ctx context.Context, err error) Response {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return errResp(http.StatusNotFound, "link not found")
	case errors.Is(err, store.ErrCodeTaken):
		return errResp(http.StatusConflict, "code already taken")
	}
	h.Log.ErrorContext(ctx, "request failed", "err", err)
	return errResp(http.StatusInternalServerError, "internal error")
}

func validURL(raw string) bool {
	if raw == "" || len(raw) > 2048 {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func jsonResp(status int, v any) Response {
	b, _ := json.Marshal(v)
	return Response{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}
}

func errResp(status int, msg string) Response {
	return jsonResp(status, map[string]string{"error": msg})
}
