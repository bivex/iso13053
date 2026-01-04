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

package handler

import (
	"context"
	"log"

	"github.com/your-org/iso13053/internal/domain/event"
)

// EventHandlerRegistry manages event handlers
type EventHandlerRegistry struct {
	handlers map[string][]event.EventHandler
}

// NewEventHandlerRegistry creates a new handler registry
func NewEventHandlerRegistry() *EventHandlerRegistry {
	return &EventHandlerRegistry{
		handlers: make(map[string][]event.EventHandler),
	}
}

// Register registers a handler for an event type
func (r *EventHandlerRegistry) Register(handler event.EventHandler) {
	eventType := handler.EventType()
	r.handlers[eventType] = append(r.handlers[eventType], handler)
}

// GetHandlers returns all handlers for an event type
func (r *EventHandlerRegistry) GetHandlers(eventType string) []event.EventHandler {
	return r.handlers[eventType]
}

// LoggingEventHandler logs all events
type LoggingEventHandler struct {
	logger Logger
}

// Logger defines the interface for logging
type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
}

// NewLoggingEventHandler creates a new logging event handler
func NewLoggingEventHandler(logger Logger) *LoggingEventHandler {
	return &LoggingEventHandler{
		logger: logger,
	}
}

// Handle logs the event
func (h *LoggingEventHandler) Handle(ctx context.Context, domainEvent event.DomainEvent) error {
	h.logger.Info("Domain event occurred",
		"event_id", domainEvent.EventID(),
		"event_type", domainEvent.EventType(),
		"aggregate_id", domainEvent.AggregateID(),
		"aggregate_type", domainEvent.AggregateType(),
		"version", domainEvent.Version(),
		"occurred_at", domainEvent.OccurredAt(),
	)
	return nil
}

// EventType returns the event type this handler processes
func (h *LoggingEventHandler) EventType() string {
	return "*" // Matches all events
}

// ConsoleLogger is a simple console logger
type ConsoleLogger struct{}

// NewConsoleLogger creates a new console logger
func NewConsoleLogger() *ConsoleLogger {
	return &ConsoleLogger{}
}

// Info logs an info message
func (l *ConsoleLogger) Info(msg string, fields ...interface{}) {
	log.Printf("[INFO] %s %v", msg, fields)
}

// Error logs an error message
func (l *ConsoleLogger) Error(msg string, fields ...interface{}) {
	log.Printf("[ERROR] %s %v", msg, fields)
}

// ReadModelSyncHandler synchronizes read models from events
type ReadModelSyncHandler struct {
	logger Logger
}

// NewReadModelSyncHandler creates a new read model sync handler
func NewReadModelSyncHandler(logger Logger) *ReadModelSyncHandler {
	return &ReadModelSyncHandler{
		logger: logger,
	}
}

// Handle synchronizes the read model based on event type
func (h *ReadModelSyncHandler) Handle(ctx context.Context, domainEvent event.DomainEvent) error {
	switch domainEvent.EventType() {
	case "PROJECT_CREATED":
		return h.syncProjectCreated(ctx, domainEvent)
	case "CTQ_DEFINED":
		return h.syncCTQDefined(ctx, domainEvent)
	case "TEAM_MEMBER_ADDED":
		return h.syncTeamMemberAdded(ctx, domainEvent)
	case "PHASE_TRANSITIONED":
		return h.syncPhaseTransitioned(ctx, domainEvent)
	case "MEASUREMENT_RECORDED":
		return h.syncMeasurementRecorded(ctx, domainEvent)
	default:
		h.logger.Info("No read model sync handler for event type",
			"event_type", domainEvent.EventType())
		return nil
	}
}

// EventType returns the event type this handler processes
func (h *ReadModelSyncHandler) EventType() string {
	return "*" // Handles multiple event types
}

// syncProjectCreated synchronizes project created event
func (h *ReadModelSyncHandler) syncProjectCreated(ctx context.Context, domainEvent event.DomainEvent) error {
	// In real implementation, this would update a read model database
	// For now, just log
	h.logger.Info("Syncing project created to read model",
		"project_id", domainEvent.AggregateID())
	return nil
}

// syncCTQDefined synchronizes CTQ defined event
func (h *ReadModelSyncHandler) syncCTQDefined(ctx context.Context, domainEvent event.DomainEvent) error {
	h.logger.Info("Syncing CTQ defined to read model",
		"project_id", domainEvent.AggregateID())
	return nil
}

// syncTeamMemberAdded synchronizes team member added event
func (h *ReadModelSyncHandler) syncTeamMemberAdded(ctx context.Context, domainEvent event.DomainEvent) error {
	h.logger.Info("Syncing team member added to read model",
		"project_id", domainEvent.AggregateID())
	return nil
}

// syncPhaseTransitioned synchronizes phase transitioned event
func (h *ReadModelSyncHandler) syncPhaseTransitioned(ctx context.Context, domainEvent event.DomainEvent) error {
	h.logger.Info("Syncing phase transition to read model",
		"project_id", domainEvent.AggregateID())
	return nil
}

// syncMeasurementRecorded synchronizes measurement recorded event
func (h *ReadModelSyncHandler) syncMeasurementRecorded(ctx context.Context, domainEvent event.DomainEvent) error {
	h.logger.Info("Syncing measurement recorded to read model",
		"project_id", domainEvent.AggregateID())
	return nil
}

// NotificationEventHandler sends notifications based on events
type NotificationEventHandler struct {
	logger Logger
}

// NewNotificationEventHandler creates a new notification event handler
func NewNotificationEventHandler(logger Logger) *NotificationEventHandler {
	return &NotificationEventHandler{
		logger: logger,
	}
}

// Handle sends notifications for important events
func (h *NotificationEventHandler) Handle(ctx context.Context, domainEvent event.DomainEvent) error {
	// Send notifications for critical events
	switch domainEvent.EventType() {
	case "PROJECT_CREATED":
		h.sendNotification(ctx, "Project Created",
			"New project has been created: "+domainEvent.AggregateID().String())
	case "PHASE_TRANSITIONED":
		h.sendNotification(ctx, "Phase Transitioned",
			"Project "+domainEvent.AggregateID().String()+" has transitioned phase")
	case "PROJECT_COMPLETED":
		h.sendNotification(ctx, "Project Completed",
			"Project "+domainEvent.AggregateID().String()+" has been completed")
	}
	return nil
}

// EventType returns the event type this handler processes
func (h *NotificationEventHandler) EventType() string {
	return "*" // Handles multiple event types
}

// sendNotification sends a notification (placeholder)
func (h *NotificationEventHandler) sendNotification(ctx context.Context, title, message string) {
	h.logger.Info("Notification sent",
		"title", title,
		"message", message)
}
