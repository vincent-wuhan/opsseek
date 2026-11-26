package authorization

import (
	"context"
	"strings"
)

type Store interface {
	ResolveScopes(context.Context, Subject, Permission) (ScopeFilter, error)
	ResolveResourceAccess(context.Context, Subject, Permission) (ResourceFilter, error)
	EnsureBootstrapAdmin(context.Context, string) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) ScopeFilter(ctx context.Context, subject Subject, permission Permission) (ScopeFilter, error) {
	if strings.TrimSpace(subject.UserID) == "" || strings.TrimSpace(string(permission)) == "" {
		return ScopeFilter{}, ErrInvalidSubject
	}
	return s.store.ResolveScopes(ctx, subject, permission)
}

func (s *Service) ResourceFilter(ctx context.Context, subject Subject, permission Permission) (ResourceFilter, error) {
	if strings.TrimSpace(subject.UserID) == "" || strings.TrimSpace(string(permission)) == "" {
		return ResourceFilter{}, ErrInvalidSubject
	}
	return s.store.ResolveResourceAccess(ctx, subject, permission)
}

func (s *Service) Authorize(ctx context.Context, subject Subject, permission Permission, targetScopeID string) error {
	filter, err := s.ScopeFilter(ctx, subject, permission)
	if err != nil {
		return err
	}
	if !filter.Allows(targetScopeID) {
		return ErrForbidden
	}
	return nil
}

func (s *Service) EnsureBootstrapAdmin(ctx context.Context, userID string) error {
	if strings.TrimSpace(userID) == "" {
		return ErrInvalidSubject
	}
	return s.store.EnsureBootstrapAdmin(ctx, userID)
}

// WithExecutionCapabilities adds the permissions that may be activated while
// an Engine request is running. They are intentionally separate from the
// request's primary resource filter: a user may diagnose a scope without
// being allowed to execute every user-authored skill in that scope.
func (s *Service) WithExecutionCapabilities(ctx context.Context, subject Subject) (context.Context, error) {
	if strings.TrimSpace(subject.UserID) == "" {
		return nil, ErrInvalidSubject
	}
	for _, permission := range []Permission{SkillExecute, ExpertUse, ExpertGroupUse} {
		filter, err := s.ScopeFilter(ctx, subject, permission)
		if err != nil {
			return nil, err
		}
		ctx = WithCapabilityFilter(ctx, filter)
	}
	return ctx, nil
}

// ExecutionContext rebuilds all server-owned filters for a durable execution.
// It is used by background work and may also be used by HTTP flows. Resource
// state is read live so revoking a permission takes effect before a recovered
// run can issue another tool call.
func (s *Service) ExecutionContext(ctx context.Context, subject Subject, operation Permission, scopeID string) (context.Context, error) {
	if strings.TrimSpace(subject.UserID) == "" || strings.TrimSpace(string(operation)) == "" {
		return nil, ErrInvalidSubject
	}
	primary, err := s.ResourceFilter(ctx, subject, operation)
	if err != nil {
		return nil, err
	}
	if scopeID != "" && !primary.Allows(scopeID, "") {
		return nil, ErrForbidden
	}
	ctx = WithResourceFilter(ctx, primary)
	use, err := s.ResourceFilter(ctx, subject, ResourceUse)
	if err != nil {
		return nil, err
	}
	ctx = WithResourceUseFilter(ctx, use)
	read, err := s.ResourceFilter(ctx, subject, ResourceRead)
	if err != nil {
		return nil, err
	}
	ctx = WithResourceReadFilter(ctx, read)
	return s.WithExecutionCapabilities(ctx, subject)
}
