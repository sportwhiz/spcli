package spaceship

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	apperr "github.com/sportwhiz/spcli/internal/errors"
)

const (
	AsyncHeaderName = "spaceship-async-operationid"
)

type Client interface {
	Do(ctx context.Context, method, path string, query map[string]string, body any, out any) (AsyncResult, error)
	GetAsyncOperation(ctx context.Context, operationID string) (AsyncOperation, error)
}

type ClientConfig struct {
	BaseURL   string
	APIKey    string
	APISecret string
	Timeout   time.Duration
}

type HTTPClient struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	httpClient *http.Client
}

type AsyncResult struct {
	AsyncID     string
	AsyncStatus string
	AsyncType   string
}

type AsyncOperation struct {
	Status     string         `json:"status"`
	Type       string         `json:"type"`
	Details    map[string]any `json:"details,omitempty"`
	StartedAt  string         `json:"startedAt,omitempty"`
	ModifiedAt string         `json:"modifiedAt,omitempty"`
	CreatedAt  string         `json:"createdAt,omitempty"`
}

type DomainAvailabilityResult struct {
	Domain         string           `json:"domain"`
	Status         string           `json:"status"`
	PremiumPricing []map[string]any `json:"premiumPricing,omitempty"`
}

type DomainListResponse struct {
	Items []DomainInfo `json:"items"`
	Total int          `json:"total"`
}

type DomainInfo struct {
	Name               string `json:"name"`
	UnicodeName        string `json:"unicodeName"`
	IsPremium          bool   `json:"isPremium"`
	AutoRenew          bool   `json:"autoRenew"`
	RegistrationDate   string `json:"registrationDate"`
	ExpirationDate     string `json:"expirationDate"`
	LifecycleStatus    string `json:"lifecycleStatus"`
	VerificationStatus string `json:"verificationStatus"`
}

type Contact struct {
	ID            string `json:"contactId,omitempty"`
	FirstName     string `json:"firstName,omitempty"`
	LastName      string `json:"lastName,omitempty"`
	Organization  string `json:"organization,omitempty"`
	Email         string `json:"email,omitempty"`
	Address1      string `json:"address1,omitempty"`
	Address2      string `json:"address2,omitempty"`
	City          string `json:"city,omitempty"`
	Country       string `json:"country,omitempty"`
	StateProvince string `json:"stateProvince,omitempty"`
	PostalCode    string `json:"postalCode,omitempty"`
	Phone         string `json:"phone,omitempty"`
	PhoneExt      string `json:"phoneExt,omitempty"`
	Fax           string `json:"fax,omitempty"`
	FaxExt        string `json:"faxExt,omitempty"`
	TaxNumber     string `json:"taxNumber,omitempty"`
}

type ContactAttribute struct {
	Type                   string `json:"type"`
	AgreementValue         bool   `json:"agreementValue"`
	Language               string `json:"language"`
	RegistrantCiraCategory string `json:"registrantCiraCategory"`
}

type DNSRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"data"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
}

type TransferState struct {
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt"`
	Direction  string `json:"direction"`
	Status     string `json:"status"`
}

type SellerHubDomain struct {
	Domain   string  `json:"domainName"`
	Price    float64 `json:"price,omitempty"`
	Currency string  `json:"currency,omitempty"`
}

func NewHTTPClient(conf ClientConfig) (*HTTPClient, error) {
	base := strings.TrimSpace(conf.BaseURL)
	if base == "" {
		base = "https://spaceship.dev"
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return nil, &apperr.AppError{Code: apperr.CodeValidation, Message: "invalid base URL", Cause: err}
	}
	if parsed.Scheme == "" {
		return nil, &apperr.AppError{Code: apperr.CodeValidation, Message: "base URL requires http or https"}
	}
	if strings.TrimSpace(conf.APIKey) == "" || strings.TrimSpace(conf.APISecret) == "" {
		return nil, &apperr.AppError{Code: apperr.CodeAuth, Message: "API key and secret are required"}
	}
	timeout := conf.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &HTTPClient{
		baseURL:    strings.TrimSuffix(parsed.String(), "/"),
		apiKey:     strings.TrimSpace(conf.APIKey),
		apiSecret:  strings.TrimSpace(conf.APISecret),
		httpClient: &http.Client{Timeout: timeout},
	}, nil
}

func (c *HTTPClient) Do(ctx context.Context, method, path string, query map[string]string, body any, out any) (AsyncResult, error) {
	target, err := c.buildURL(path, query)
	if err != nil {
		return AsyncResult{}, err
	}
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return AsyncResult{}, &apperr.AppError{Code: apperr.CodeInternal, Message: "failed serializing request body", Cause: err}
		}
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bodyReader)
	if err != nil {
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeInternal, Message: "request build failed", Cause: err}
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("X-API-Secret", c.apiSecret)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "spcli")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeProvider, Message: "provider request failed", Retryable: true, Cause: err}
	}
	defer resp.Body.Close()

	raw, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeProvider, Message: "failed reading provider response", Retryable: true, Cause: readErr}
	}

	if out != nil && len(raw) > 0 && resp.StatusCode != http.StatusNoContent {
		if err := json.Unmarshal(raw, out); err != nil {
			return AsyncResult{}, &apperr.AppError{Code: apperr.CodeProvider, Message: "failed decoding provider response", Cause: err}
		}
	}

	meta := parseAsyncFromResponse(resp, raw)
	switch {
	case resp.StatusCode == http.StatusAccepted:
		if meta.AsyncID == "" {
			return AsyncResult{}, &apperr.AppError{Code: apperr.CodeProvider, Message: "async response missing operation id", Details: map[string]any{"status": resp.StatusCode}}
		}
		if meta.AsyncStatus == "" {
			meta.AsyncStatus = "pending"
		}
		return meta, nil
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return meta, nil
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeAuth, Message: "provider authentication failed", Details: map[string]any{"status": resp.StatusCode}}
	case resp.StatusCode == http.StatusTooManyRequests:
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeRateLimited, Message: "rate limit exceeded", Retryable: true, Details: map[string]any{"status": resp.StatusCode, "provider": parseProviderError(raw)}}
	case resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity || resp.StatusCode == http.StatusNotFound:
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeValidation, Message: "request rejected by provider", Retryable: false, Details: parseProviderError(raw)}
	case resp.StatusCode == http.StatusNotImplemented:
		return AsyncResult{}, &apperr.AppError{
			Code:    apperr.CodeNotImplemented,
			Message: "provider endpoint is not implemented",
			Details: map[string]any{"status": resp.StatusCode, "provider": parseProviderError(raw)},
		}
	case resp.StatusCode >= 500:
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeProvider, Message: "provider internal error", Retryable: true, Details: parseProviderError(raw)}
	default:
		return AsyncResult{}, &apperr.AppError{Code: apperr.CodeProvider, Message: "provider returned unexpected response", Details: map[string]any{"status": resp.StatusCode, "provider": parseProviderError(raw)}}
	}
}

func (c *HTTPClient) GetAsyncOperation(ctx context.Context, operationID string) (AsyncOperation, error) {
	if strings.TrimSpace(operationID) == "" {
		return AsyncOperation{}, &apperr.AppError{Code: apperr.CodeValidation, Message: "operationId is required"}
	}
	var out AsyncOperation
	_, err := c.Do(ctx, http.MethodGet, "/api/v1/async-operations/"+url.PathEscape(operationID), nil, nil, &out)
	return out, err
}

func (c *HTTPClient) buildURL(path string, query map[string]string) (string, error) {
	if path == "" {
		return "", &apperr.AppError{Code: apperr.CodeValidation, Message: "request path is required"}
	}
	normalized := strings.TrimPrefix(path, "/")
	full, err := url.Parse(c.baseURL + "/" + normalized)
	if err != nil {
		return "", &apperr.AppError{Code: apperr.CodeInternal, Message: "invalid request path", Cause: err}
	}
	if len(query) > 0 {
		q := full.Query()
		for k, v := range query {
			if strings.TrimSpace(v) != "" {
				q.Set(k, v)
			}
		}
		full.RawQuery = q.Encode()
	}
	return full.String(), nil
}

func parseAsyncFromResponse(resp *http.Response, body []byte) AsyncResult {
	res := AsyncResult{
		AsyncID: strings.TrimSpace(resp.Header.Get(AsyncHeaderName)),
	}
	if res.AsyncStatus == "" {
		var parsed map[string]any
		if len(body) > 0 {
			if json.Unmarshal(body, &parsed) == nil {
				if status, ok := parsed["status"]; ok {
					res.AsyncStatus = toString(status)
				}
				if typ, ok := parsed["type"]; ok {
					res.AsyncType = toString(typ)
				}
			}
		}
	}
	return res
}

func parseProviderError(raw []byte) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{"raw": string(raw)}
	}
	return out
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}
