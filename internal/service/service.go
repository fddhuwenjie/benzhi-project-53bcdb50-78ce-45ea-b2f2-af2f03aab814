package service

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/store"
)

type Service struct {
	repo  store.Repository
	locks *lockRegistry
	now   func() time.Time
}

func New(repo store.Repository) *Service {
	return &Service{repo: repo, locks: newLockRegistry(), now: time.Now}
}

// commandHash computes the idempotency digest for a command. The digest binds
// together the command's concrete operation type and its full serialized body
// so that the same request_id reused for a different operation, a different
// path target (batch id) or a different body is detected as a mismatch and
// rejected with request_id_reused instead of replaying an unrelated result.
//
// Path-targeted commands carry BatchID with json:"-", so it is absent from the
// JSON body and must be folded in explicitly; the Go type name distinguishes
// structurally identical command types such as PrepareSampleCommand and
// BeginReinspectionCommand that otherwise serialize identically.
func commandHash(command any) (string, error) {
	data, err := json.Marshal(command)
	if err != nil {
		return "", fmt.Errorf("编码命令: %w", err)
	}
	typeName := reflect.TypeOf(command).Name()
	batchID := pathBatchID(command)
	input := typeName + "\n" + batchID + "\n" + string(data)
	return domain.DigestBytes([]byte(input)), nil
}

// pathBatchID extracts the BatchID field value from path-targeted commands so
// that it participates in the idempotency digest even though it is serialized
// with json:"-" and therefore absent from the JSON body.
func pathBatchID(command any) string {
	v := reflect.ValueOf(command)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return ""
	}
	field := v.FieldByName("BatchID")
	if !field.IsValid() || field.Kind() != reflect.String {
		return ""
	}
	return field.String()
}

func (s *Service) replay(meta domain.CommandMeta, command any) (*domain.CommandResult, string, error) {
	if err := domain.ValidateMeta(meta); err != nil {
		return nil, "", err
	}
	hash, err := commandHash(command)
	if err != nil {
		return nil, "", err
	}
	result, err := s.repo.LookupRequest(meta.RequestID, hash)
	return result, hash, err
}

func (s *Service) loadMutable(batchID string, meta domain.CommandMeta) (*domain.CollationBatch, error) {
	if strings.TrimSpace(batchID) == "" {
		return nil, domain.Invalid("batch_id", "批次标识不能为空")
	}
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return nil, err
	}
	if err := batch.ValidateMutable(meta.ExpectedRevision); err != nil {
		return nil, err
	}
	return batch, nil
}

func resultFor(batch *domain.CollationBatch, data any) domain.CommandResult {
	return domain.CommandResult{BatchID: batch.ID, Revision: batch.Revision, Status: batch.Status, Data: data}
}

func increment(batch *domain.CollationBatch) { batch.Revision++ }

func (s *Service) GetBatch(id string) (*domain.CollationBatch, error) { return s.repo.GetBatch(id) }

func (s *Service) ListBatches() ([]*domain.CollationBatch, error) { return s.repo.ListBatches() }

func (s *Service) Evidence(id string) (*domain.EvidencePackage, error) {
	batch, err := s.repo.GetBatch(id)
	if err != nil {
		return nil, err
	}
	if batch.Status != domain.StatusSealed || batch.Manifest == nil {
		return nil, domain.Conflict("not_sealed", "批次尚未封存，不能读取证据包")
	}
	events, err := s.repo.AuditForBatch(id)
	if err != nil {
		return nil, err
	}
	return &domain.EvidencePackage{Batch: batch, Manifest: batch.Manifest, AuditEvents: events}, nil
}

func (s *Service) Audit(id string) ([]domain.AuditEvent, error) {
	if _, err := s.repo.GetBatch(id); err != nil {
		return nil, err
	}
	return s.repo.AuditForBatch(id)
}

func (s *Service) Ready() error { return s.repo.Verify() }
