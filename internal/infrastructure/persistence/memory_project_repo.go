/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:26:50
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package persistence

import (
	"context"
	"fmt"
	"sync"

	"github.com/your-org/iso13053/internal/domain/entity"
	"github.com/your-org/iso13053/internal/domain/port"
	"github.com/your-org/iso13053/internal/domain/valueobject"
)

// InMemoryProjectRepository implements ProjectRepository in memory
type InMemoryProjectRepository struct {
	mu       sync.RWMutex
	projects map[valueobject.ID]*entity.Project
}

// NewInMemoryProjectRepository creates a new in-memory project repository
func NewInMemoryProjectRepository() *InMemoryProjectRepository {
	return &InMemoryProjectRepository{
		projects: make(map[valueobject.ID]*entity.Project),
	}
}

// Save stores a project
func (r *InMemoryProjectRepository) Save(ctx context.Context, project *entity.Project) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.projects[project.ID()] = project
	return nil
}

// FindByID retrieves a project by ID
func (r *InMemoryProjectRepository) FindByID(ctx context.Context, id valueobject.ID) (*entity.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	project, ok := r.projects[id]
	if !ok {
		return nil, fmt.Errorf("project not found: %s", id.String())
	}

	return project, nil
}

// Delete removes a project
func (r *InMemoryProjectRepository) Delete(ctx context.Context, id valueobject.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.projects, id)
	return nil
}

// InMemoryProjectQueryRepository implements ProjectQueryRepository in memory
type InMemoryProjectQueryRepository struct {
	mu       sync.RWMutex
	projects map[string]*port.ProjectView
}

// NewInMemoryProjectQueryRepository creates a new in-memory query repository
func NewInMemoryProjectQueryRepository() *InMemoryProjectQueryRepository {
	return &InMemoryProjectQueryRepository{
		projects: make(map[string]*port.ProjectView),
	}
}

// FindByID retrieves a project view by ID
func (r *InMemoryProjectQueryRepository) FindByID(ctx context.Context, id valueobject.ID) (*port.ProjectView, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	view, ok := r.projects[id.String()]
	if !ok {
		return nil, fmt.Errorf("project not found: %s", id.String())
	}

	return view, nil
}

// List retrieves projects with optional filtering
func (r *InMemoryProjectQueryRepository) List(ctx context.Context, filter *port.ProjectFilter) ([]*port.ProjectView, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	views := make([]*port.ProjectView, 0, len(r.projects))
	for _, view := range r.projects {
		// Apply filters (simplified)
		views = append(views, view)
	}

	return views, nil
}

// Count returns count of projects matching filter
func (r *InMemoryProjectQueryRepository) Count(ctx context.Context, filter *port.ProjectFilter) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.projects), nil
}
