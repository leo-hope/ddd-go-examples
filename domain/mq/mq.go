// Package mq defines the domain contract for message publishing.
package mq

// MessageQueue publishes messages to a message broker.
type MessageQueue interface {
	Push(message string) error
}
