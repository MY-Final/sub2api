package service

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type ticketTestSettings struct {
	mu     sync.RWMutex
	values map[string]string
}

func newTicketTestSettings(values map[string]string) *ticketTestSettings {
	copied := make(map[string]string, len(values))
	for key, value := range values {
		copied[key] = value
	}
	return &ticketTestSettings{values: copied}
}

func (s *ticketTestSettings) Get(_ context.Context, key string) (*Setting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: value}, nil
}

func (s *ticketTestSettings) GetValue(_ context.Context, key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (s *ticketTestSettings) Set(_ context.Context, key, value string) error {
	s.mu.Lock()
	s.values[key] = value
	s.mu.Unlock()
	return nil
}

func (s *ticketTestSettings) GetMultiple(
	_ context.Context,
	keys []string,
) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (s *ticketTestSettings) SetMultiple(
	_ context.Context,
	values map[string]string,
) error {
	s.mu.Lock()
	for key, value := range values {
		s.values[key] = value
	}
	s.mu.Unlock()
	return nil
}

func (s *ticketTestSettings) GetAll(context.Context) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.values))
	for key, value := range s.values {
		out[key] = value
	}
	return out, nil
}

func (s *ticketTestSettings) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	delete(s.values, key)
	s.mu.Unlock()
	return nil
}

func (s *ticketTestSettings) set(key, value string) {
	_ = s.Set(context.Background(), key, value)
}

func (s *ticketTestSettings) value(key string) string {
	value, _ := s.GetValue(context.Background(), key)
	return value
}

type ticketTestStorageBackend struct {
	mu            sync.Mutex
	config        domain.TicketStorageConfig
	loadErr       error
	putErr        error
	getErr        error
	deleteErr     error
	putCalls      int
	putFailAt     int
	objects       map[string][]byte
	contentTypes  map[string]string
	events        []string
	loadCalls     int
	invalidated   int
	onPut         func(objectKey string)
	onDelete      func(objectKey string)
	missingGetErr error
	deleteFailure map[string]error
}

func newTicketTestStorageBackend() *ticketTestStorageBackend {
	return &ticketTestStorageBackend{
		objects:       make(map[string][]byte),
		contentTypes:  make(map[string]string),
		deleteFailure: make(map[string]error),
	}
}

func (b *ticketTestStorageBackend) LoadConfig(
	context.Context,
) (domain.TicketStorageConfig, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.loadCalls++
	if b.loadErr != nil {
		return domain.TicketStorageConfig{}, b.loadErr
	}
	return b.config, nil
}

func (b *ticketTestStorageBackend) PutWithConfig(
	_ context.Context,
	_ domain.TicketStorageConfig,
	key string,
	data []byte,
	contentType string,
) error {
	b.mu.Lock()
	b.events = append(b.events, "put:"+key)
	b.putCalls++
	onPut := b.onPut
	putErr := b.putErr
	if putErr == nil && b.putFailAt > 0 && b.putCalls == b.putFailAt {
		putErr = errors.New("put failed")
	}
	b.mu.Unlock()
	if onPut != nil {
		onPut(key)
	}
	if putErr != nil {
		return putErr
	}
	b.mu.Lock()
	b.objects[key] = append([]byte(nil), data...)
	b.contentTypes[key] = contentType
	b.mu.Unlock()
	return nil
}

func (b *ticketTestStorageBackend) GetWithConfig(
	_ context.Context,
	_ domain.TicketStorageConfig,
	key string,
) ([]byte, string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, "get:"+key)
	if b.getErr != nil {
		return nil, "", b.getErr
	}
	data, ok := b.objects[key]
	if !ok {
		if b.missingGetErr != nil {
			return nil, "", b.missingGetErr
		}
		return nil, "", domain.ErrTicketObjectNotFound
	}
	return append([]byte(nil), data...), b.contentTypes[key], nil
}

func (b *ticketTestStorageBackend) DeleteWithConfig(
	_ context.Context,
	_ domain.TicketStorageConfig,
	key string,
) error {
	b.mu.Lock()
	b.events = append(b.events, "delete:"+key)
	onDelete := b.onDelete
	deleteErr := b.deleteErr
	if deleteErr == nil {
		deleteErr = b.deleteFailure[key]
	}
	b.mu.Unlock()
	if onDelete != nil {
		onDelete(key)
	}
	if deleteErr != nil {
		return deleteErr
	}
	b.mu.Lock()
	delete(b.objects, key)
	b.mu.Unlock()
	return nil
}

func (b *ticketTestStorageBackend) Put(
	ctx context.Context,
	key string,
	data []byte,
	contentType string,
) error {
	return b.PutWithConfig(ctx, b.config, key, data, contentType)
}

func (b *ticketTestStorageBackend) Get(
	ctx context.Context,
	key string,
) ([]byte, string, error) {
	return b.GetWithConfig(ctx, b.config, key)
}

func (b *ticketTestStorageBackend) Delete(ctx context.Context, key string) error {
	return b.DeleteWithConfig(ctx, b.config, key)
}

func (b *ticketTestStorageBackend) Invalidate() {
	b.mu.Lock()
	b.invalidated++
	b.mu.Unlock()
}

func (b *ticketTestStorageBackend) recordedEvents() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.events...)
}

type ticketTestStorageRepo struct {
	mu                sync.Mutex
	objects           map[int64]domain.TicketStoredObject
	nextID            int64
	createCalls       int
	failCreateAt      int
	createErr         error
	listErr           error
	completeErr       error
	completeCalls     int
	countCalls        int
	attachedObjectKey map[string]bool
}

func newTicketTestStorageRepo() *ticketTestStorageRepo {
	return &ticketTestStorageRepo{
		objects:           make(map[int64]domain.TicketStoredObject),
		attachedObjectKey: make(map[string]bool),
	}
}

func (r *ticketTestStorageRepo) CountStoredObjects(context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.countCalls++
	return int64(len(r.objects)), nil
}

func (r *ticketTestStorageRepo) CreateStoredObject(
	_ context.Context,
	object *domain.TicketStoredObject,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.createCalls++
	if r.failCreateAt > 0 && r.createCalls == r.failCreateAt {
		if r.createErr != nil {
			return r.createErr
		}
		return errors.New("journal insert failed")
	}
	r.nextID++
	object.ID = r.nextID
	r.objects[object.ID] = *object
	return nil
}

func (r *ticketTestStorageRepo) ListDueStoredObjects(
	_ context.Context,
	now time.Time,
	afterID int64,
	limit int,
) ([]domain.TicketStoredObject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.listErr != nil {
		return nil, r.listErr
	}
	ids := make([]int64, 0, len(r.objects))
	for id := range r.objects {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]domain.TicketStoredObject, 0, limit)
	for _, id := range ids {
		if id <= afterID {
			continue
		}
		object := r.objects[id]
		expired := !object.ExpiresAt.After(now)
		orphan := !object.CreatedAt.After(now.Add(-domain.TicketStorageOrphanGrace)) &&
			!r.attachedObjectKey[object.ObjectKey]
		if !expired && !orphan {
			continue
		}
		out = append(out, object)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *ticketTestStorageRepo) CompleteObjectDeletion(
	_ context.Context,
	objectID int64,
	_ string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.completeCalls++
	if r.completeErr != nil {
		return r.completeErr
	}
	delete(r.objects, objectID)
	return nil
}

func (r *ticketTestStorageRepo) objectCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.objects)
}

func (r *ticketTestStorageRepo) objectKeys() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	keys := make([]string, 0, len(r.objects))
	for _, object := range r.objects {
		keys = append(keys, object.ObjectKey)
	}
	sort.Strings(keys)
	return keys
}
