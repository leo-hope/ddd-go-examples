// Package mq provides a stub message-queue implementation.
package mq

import "log/slog"

// MessageQueueImpl is a no-op message queue used for demo purposes.
type MessageQueueImpl struct{}

func New() *MessageQueueImpl { return &MessageQueueImpl{} }

func (m *MessageQueueImpl) Push(message string) error {
	slog.Info("mq.Push", "message", message)
	return nil
}
