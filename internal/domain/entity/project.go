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

package entity

import (
	"fmt"
	"time"

	domainerror "github.com/your-org/iso13053/internal/domain/error"
	"github.com/your-org/iso13053/internal/domain/valueobject"
)

// Project represents a Six Sigma improvement project
type Project struct {
	id          valueobject.ID
	name        string
	problem     string
	goal        string
	phase       domainerror.Phase
	team        []TeamMember
	ctqs        []valueobject.CTQ
	sipoc       *SIPOC
	createdAt   time.Time
	startedAt   *time.Time
	completedAt *time.Time
	version     int
}

// TeamMember represents a project team member with RACI roles
type TeamMember struct {
	ID       valueobject.ID
	Name     string
	Role     string   // e.g., "Black Belt", "Green Belt", "Process Owner"
	RACIRole RACIRole // Responsible, Accountable, Consulted, Informed
}

// RACIRole represents RACI matrix role
type RACIRole string

const (
	RACIResponsible RACIRole = "RESPONSIBLE"
	RACIAccountable RACIRole = "ACCOUNTABLE"
	RACIConsulted   RACIRole = "CONSULTED"
	RACIInformed    RACIRole = "INFORMED"
)

// SIPOC represents Suppliers-Inputs-Process-Outputs-Customers diagram
type SIPOC struct {
	Suppliers []string
	Inputs    []string
	Process   string
	Outputs   []string
	Customers []string
}

// NewProject creates a new Six Sigma project
func NewProject(name, problem, goal string) (*Project, error) {
	if name == "" {
		return nil, domainerror.NewDomainError(domainerror.ErrCodeProjectNotFound, "project name cannot be empty")
	}
	if problem == "" {
		return nil, domainerror.NewDomainError(domainerror.ErrCodeProjectNotFound, "problem statement cannot be empty")
	}
	if goal == "" {
		return nil, domainerror.NewDomainError(domainerror.ErrCodeProjectNotFound, "project goal cannot be empty")
	}

	now := time.Now()
	return &Project{
		id:        valueobject.NewID(),
		name:      name,
		problem:   problem,
		goal:      goal,
		phase:     domainerror.PhaseDefine,
		team:      []TeamMember{},
		ctqs:      []valueobject.CTQ{},
		createdAt: now,
		version:   1,
	}, nil
}

// ID returns project ID
func (p *Project) ID() valueobject.ID {
	return p.id
}

// Name returns project name
func (p *Project) Name() string {
	return p.name
}

// Problem returns the problem statement
func (p *Project) Problem() string {
	return p.problem
}

// Goal returns the project goal
func (p *Project) Goal() string {
	return p.goal
}

// Phase returns the current DMAIC phase
func (p *Project) Phase() domainerror.Phase {
	return p.phase
}

// Team returns the project team
func (p *Project) Team() []TeamMember {
	return p.team
}

// CTQs returns critical-to-quality characteristics
func (p *Project) CTQs() []valueobject.CTQ {
	return p.ctqs
}

// SIPOC returns the SIPOC diagram
func (p *Project) SIPOC() *SIPOC {
	return p.sipoc
}

// CreatedAt returns when the project was created
func (p *Project) CreatedAt() time.Time {
	return p.createdAt
}

// Version returns the project version (for optimistic concurrency)
func (p *Project) Version() int {
	return p.version
}

// AddTeamMember adds a team member to the project
func (p *Project) AddTeamMember(member TeamMember) error {
	// Check if member already exists
	for _, m := range p.team {
		if m.ID.Equals(member.ID) {
			return domainerror.NewDomainError(domainerror.ErrCodeProjectNotFound,
				fmt.Sprintf("team member %s already exists", m.ID))
		}
	}
	p.team = append(p.team, member)
	p.incrementVersion()
	return nil
}

// AddCTQ adds a critical-to-quality characteristic to the project
func (p *Project) AddCTQ(ctq valueobject.CTQ) error {
	// Check if CTQ with same name already exists
	for _, c := range p.ctqs {
		if c.Name() == ctq.Name() {
			return domainerror.NewDomainError(domainerror.ErrCodeCTQAlreadyDefined,
				fmt.Sprintf("CTQ %s already defined", ctq.Name()))
		}
	}
	p.ctqs = append(p.ctqs, ctq)
	p.incrementVersion()
	return nil
}

// SetSIPOC sets the SIPOC diagram for the project
func (p *Project) SetSIPOC(sipoc SIPOC) {
	p.sipoc = &sipoc
	p.incrementVersion()
}

// incrementVersion increments the project version
func (p *Project) incrementVersion() {
	p.version++
}
