package services

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sportwhiz/spcli/internal/app"
	apperr "github.com/sportwhiz/spcli/internal/errors"
	"github.com/sportwhiz/spcli/internal/idempotency"
	"github.com/sportwhiz/spcli/internal/rate"
	"github.com/sportwhiz/spcli/internal/spaceship"
	"github.com/sportwhiz/spcli/internal/store"
)

type Service struct {
	RT     *app.Runtime
	Client spaceship.Client
}

type AsyncAwareResult struct {
	Result        any
	AsyncID       string
	AsyncStatus   string
	AsyncType     string
	AsyncWaited   bool
	RawStatusCode int
}

func New(rt *app.Runtime, client spaceship.Client) *Service {
	return &Service{
		RT:     rt,
		Client: client,
	}
}

func (s *Service) request(ctx context.Context, method, path string, query map[string]string, body any, out any) (AsyncAwareResult, error) {
	var outErr error
	meta := AsyncAwareResult{}
	err := rate.Retry(ctx, s.RT.Cfg.RetryAttempts, time.Duration(s.RT.Cfg.RetryDelayMs)*time.Millisecond, func() (bool, error) {
		if err := s.RT.Limiter.Wait(ctx); err != nil {
			return false, err
		}
		meta.Result = out
		responseMeta, err := s.Client.Do(ctx, method, path, query, body, out)
		meta.AsyncID = responseMeta.AsyncID
		meta.AsyncStatus = responseMeta.AsyncStatus
		meta.AsyncType = responseMeta.AsyncType
		if err == nil {
			return false, nil
		}
		appErr := appError(err)
		if appErr != nil && (appErr.Retryable || appErr.Code == apperr.CodeRateLimited) {
			outErr = err
			return true, err
		}
		outErr = err
		return false, err
	})
	if err != nil {
		return AsyncAwareResult{}, outErr
	}
	return meta, nil
}

func (s *Service) DomainsList(ctx context.Context, take, skip int, orderBy string) (spaceship.DomainListResponse, error) {
	var out spaceship.DomainListResponse
	query := map[string]string{
		"take": fmt.Sprintf("%d", take),
		"skip": fmt.Sprintf("%d", skip),
	}
	if strings.TrimSpace(orderBy) != "" {
		query["orderBy"] = orderBy
	}
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains", query, nil, &out)
	return out, err
}

func (s *Service) DomainAvailable(ctx context.Context, domain string) (spaceship.DomainAvailabilityResult, error) {
	var out spaceship.DomainAvailabilityResult
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/available", nil, nil, &out)
	return out, err
}

func (s *Service) DomainAvailableBulk(ctx context.Context, domains []string) ([]spaceship.DomainAvailabilityResult, error) {
	body := map[string]any{"domains": domains}
	var out []spaceship.DomainAvailabilityResult
	_, err := s.request(ctx, http.MethodPost, "/api/v1/domains/available", nil, body, &out)
	return out, err
}

func (s *Service) DomainInfo(ctx context.Context, domain string) (spaceship.DomainInfo, error) {
	var out spaceship.DomainInfo
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain), nil, nil, &out)
	return out, err
}

func (s *Service) DomainGet(ctx context.Context, domain string) (spaceship.DomainInfo, error) {
	return s.DomainInfo(ctx, domain)
}

func (s *Service) DomainContacts(ctx context.Context, domain string, payload any) (any, error) {
	var out any
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPut
	}
	_, err := s.request(ctx, method, "/api/v1/domains/"+pathEscape(domain)+"/contacts", nil, payload, &out)
	return out, err
}

func (s *Service) DomainNameservers(ctx context.Context, domain string, payload any) (any, error) {
	var out any
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPut
	}
	_, err := s.request(ctx, method, "/api/v1/domains/"+pathEscape(domain)+"/nameservers", nil, payload, &out)
	return out, err
}

func (s *Service) DomainPersonalNameserversList(ctx context.Context, domain string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/personal-nameservers", nil, nil, &out)
	return out, err
}

func (s *Service) DomainPersonalNameserverGet(ctx context.Context, domain, host string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/personal-nameservers/"+pathEscape(host), nil, nil, &out)
	return out, err
}

func (s *Service) DomainPersonalNameserverPut(ctx context.Context, domain, host string, payload any) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodPut, "/api/v1/domains/"+pathEscape(domain)+"/personal-nameservers/"+pathEscape(host), nil, payload, &out)
	return out, err
}

func (s *Service) DomainPersonalNameserverDelete(ctx context.Context, domain, host string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodDelete, "/api/v1/domains/"+pathEscape(domain)+"/personal-nameservers/"+pathEscape(host), nil, nil, &out)
	return out, err
}

func (s *Service) DomainEmailProtection(ctx context.Context, domain string, payload any) (any, error) {
	var out any
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPut
	}
	_, err := s.request(ctx, method, "/api/v1/domains/"+pathEscape(domain)+"/privacy/email-protection-preference", nil, payload, &out)
	return out, err
}

func (s *Service) DomainPrivacyPreference(ctx context.Context, domain string, payload any) (any, error) {
	var out any
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPut
	}
	_, err := s.request(ctx, method, "/api/v1/domains/"+pathEscape(domain)+"/privacy/preference", nil, payload, &out)
	return out, err
}

func (s *Service) DomainTransferLock(ctx context.Context, domain string, payload any) (any, error) {
	var out any
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPut
	}
	_, err := s.request(ctx, method, "/api/v1/domains/"+pathEscape(domain)+"/transfer/lock", nil, payload, &out)
	return out, err
}

func (s *Service) DomainTransferStatus(ctx context.Context, domain string) (spaceship.TransferState, error) {
	var out spaceship.TransferState
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/transfer", nil, nil, &out)
	return out, err
}

func (s *Service) DomainTransferAuthCode(ctx context.Context, domain string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/transfer/auth-code", nil, nil, &out)
	return out, err
}

func (s *Service) DomainAuthCode(ctx context.Context, domain string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/auth-code", nil, nil, &out)
	return out, err
}

func (s *Service) DomainAutoRenewGet(ctx context.Context, domain string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/domains/"+pathEscape(domain)+"/autorenew", nil, nil, &out)
	return out, err
}

func (s *Service) DomainAutoRenewUpdate(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "domain auto-renew update requires --apply or --auto-approve",
		}, AsyncAwareResult{}, nil
	}
	return s.mutating(ctx, "domains_auto_renew", domain, "/api/v1/domains/"+pathEscape(domain)+"/autorenew", http.MethodPut, payload)
}

func (s *Service) DomainRegister(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "domain register requires --apply or --auto-approve",
		}, AsyncAwareResult{}, nil
	}
	return s.mutating(ctx, "domains_register", domain, "/api/v1/domains/"+pathEscape(domain), http.MethodPost, payload)
}

func (s *Service) DomainRenew(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "domain renew requires --apply or --auto-approve",
		}, AsyncAwareResult{}, nil
	}
	return s.mutating(ctx, "domains_renew", domain, "/api/v1/domains/"+pathEscape(domain)+"/renew", http.MethodPost, payload)
}

func (s *Service) DomainRestore(ctx context.Context, domain string, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "domain restore requires --apply or --auto-approve",
		}, AsyncAwareResult{}, nil
	}
	return s.mutating(ctx, "domains_restore", domain, "/api/v1/domains/"+pathEscape(domain)+"/restore", http.MethodPost, map[string]any{})
}

func (s *Service) DomainTransfer(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "domain transfer requires --apply or --auto-approve",
		}, AsyncAwareResult{}, nil
	}
	return s.mutating(ctx, "domains_transfer", domain, "/api/v1/domains/"+pathEscape(domain)+"/transfer", http.MethodPost, payload)
}

func (s *Service) DomainDelete(ctx context.Context, domain string, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	return s.deleteWithSafety(ctx, domain, execute, autoApprove)
}

func (s *Service) deleteWithSafety(ctx context.Context, domain string, execute bool, autoApprove bool) (any, AsyncAwareResult, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "domain delete requires --apply or --auto-approve",
		}, AsyncAwareResult{}, nil
	}
	return s.mutating(ctx, "domains_delete", domain, "/api/v1/domains/"+pathEscape(domain), http.MethodDelete, nil)
}

func (s *Service) ContactSave(ctx context.Context, payload any) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodPut, "/api/v1/contacts", nil, payload, &out)
	return out, err
}

func (s *Service) ContactGet(ctx context.Context, contact string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/contacts/"+pathEscape(contact), nil, nil, &out)
	return out, err
}

func (s *Service) ContactAttributeSave(ctx context.Context, payload any) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodPut, "/api/v1/contacts/attributes", nil, payload, &out)
	return out, err
}

func (s *Service) ContactAttributeGet(ctx context.Context, id string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/contacts/attributes/"+pathEscape(id), nil, nil, &out)
	return out, err
}

func (s *Service) DNSRecordsList(ctx context.Context, domain string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/dns/records/"+pathEscape(domain), nil, nil, &out)
	return out, err
}

func (s *Service) DNSRecordsSave(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "dns-record save requires --apply or --auto-approve",
		}, nil
	}
	var out any
	_, err := s.request(ctx, http.MethodPut, "/api/v1/dns/records/"+pathEscape(domain), nil, payload, &out)
	return out, err
}

func (s *Service) DNSRecordsDelete(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "dns-record delete requires --apply or --auto-approve",
		}, nil
	}
	var out any
	_, err := s.request(ctx, http.MethodDelete, "/api/v1/dns/records/"+pathEscape(domain), nil, payload, &out)
	return out, err
}

func (s *Service) SellerHubCheckoutLink(ctx context.Context, payload any) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodPost, "/api/v1/sellerhub/checkout-links", nil, payload, &out)
	return out, err
}

func (s *Service) SellerHubDomainsList(ctx context.Context, take, skip int) (any, error) {
	query := map[string]string{
		"take": fmt.Sprintf("%d", take),
		"skip": fmt.Sprintf("%d", skip),
	}
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/sellerhub/domains", query, nil, &out)
	return out, err
}

func (s *Service) SellerHubDomainGet(ctx context.Context, domain string) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/sellerhub/domains/"+pathEscape(domain), nil, nil, &out)
	return out, err
}

func (s *Service) SellerHubDomainCreate(ctx context.Context, payload any, execute bool, autoApprove bool) (any, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "sellerhub domain create requires --apply or --auto-approve",
		}, nil
	}
	var out any
	_, err := s.request(ctx, http.MethodPost, "/api/v1/sellerhub/domains", nil, payload, &out)
	return out, err
}

func (s *Service) SellerHubDomainUpdate(ctx context.Context, domain string, payload any, execute bool, autoApprove bool) (any, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "sellerhub domain update requires --apply or --auto-approve",
		}, nil
	}
	var out any
	_, err := s.request(ctx, http.MethodPatch, "/api/v1/sellerhub/domains/"+pathEscape(domain), nil, payload, &out)
	return out, err
}

func (s *Service) SellerHubDomainDelete(ctx context.Context, domain string, execute bool, autoApprove bool) (any, error) {
	if !s.isSafeToExecute(execute, autoApprove) {
		return map[string]any{
			"requires_apply": true,
			"reason":         "sellerhub domain delete requires --apply or --auto-approve",
		}, nil
	}
	var out any
	_, err := s.request(ctx, http.MethodDelete, "/api/v1/sellerhub/domains/"+pathEscape(domain), nil, nil, &out)
	return out, err
}

func (s *Service) SellerHubVerificationRecords(ctx context.Context) (any, error) {
	var out any
	_, err := s.request(ctx, http.MethodGet, "/api/v1/sellerhub/verification-records", nil, nil, &out)
	return out, err
}

func (s *Service) AsyncGet(ctx context.Context, operationID string) (spaceship.AsyncOperation, error) {
	return s.Client.GetAsyncOperation(ctx, operationID)
}

func (s *Service) mutating(ctx context.Context, opType, domain, path, method string, payload any) (any, AsyncAwareResult, error) {
	key := idempotency.OperationKey(opType, domain, payload)
	if existing, err := store.FindByOperationKey(key); err == nil && existing != nil {
		return map[string]any{
				"operation_key":      key,
				"operation_replayed": true,
				"async_operation_id": existing.AsyncOperationID,
			}, AsyncAwareResult{
				AsyncID:     existing.AsyncOperationID,
				AsyncStatus: existing.Status,
				AsyncType:   opType,
			}, nil
	}
	rec := store.OperationRecord{
		OperationKey:     key,
		AsyncOperationID: "",
		Type:             opType,
		Domain:           domain,
		Status:           "pending",
		CreatedAt:        time.Now().UTC(),
	}
	_ = store.AppendOperation(rec)

	var out any
	meta, err := s.request(ctx, method, path, nil, payload, &out)
	if err != nil {
		rec.Status = "failed"
		_ = store.UpsertOperation(rec)
		return nil, AsyncAwareResult{}, err
	}
	if meta.AsyncID != "" {
		rec.AsyncOperationID = meta.AsyncID
		rec.Status = "pending"
	} else {
		rec.Status = "success"
	}
	_ = store.UpsertOperation(rec)
	return out, meta, nil
}

func (s *Service) isSafeToExecute(apply bool, autoApprove bool) bool {
	if !s.RT.Cfg.SafetyRequireApply {
		return true
	}
	return apply || autoApprove
}

func (s *Service) asyncFromPath(path string) string {
	if strings.Contains(path, "/transfer") {
		return "domains_transfer"
	}
	if strings.Contains(path, "/restore") {
		return "domains_restore"
	}
	if strings.Contains(path, "/renew") {
		return "domains_renew"
	}
	if strings.Contains(path, "/autorenew") {
		return "domains_autorenew"
	}
	return "operation"
}

func (s *Service) pathToAsyncType(path string) string {
	return s.asyncFromPath(path)
}

func (s *Service) _ignore() {}

func pathEscape(v string) string {
	return url.PathEscape(strings.TrimSpace(v))
}

func appError(err error) *apperr.AppError {
	var out *apperr.AppError
	if err == nil {
		return nil
	}
	if apperr.As(err, &out) {
		return out
	}
	return &apperr.AppError{Code: apperr.CodeProvider, Message: err.Error()}
}
