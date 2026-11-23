// Package storage wraps the self-hosted Appwrite storage surface used by Gin
// services.
//
// The service is a thin layer over the SDK storage API. The only value it adds
// is building browser-facing URLs from the public endpoint.
package storage

import (
	"errors"

	"github.com/appwrite/sdk-for-go/v7/client"
	"github.com/appwrite/sdk-for-go/v7/storage"
)

// Service exposes the storage operations the library supports.
type Service struct {
	sdk             *storage.Storage
	defaultBucketID string
	endpoint        string
	projectID       string
}

// New builds a storage Service around an SDK client.
//
// endpoint is the base for file URLs and is stored unchanged. projectID is
// needed because file URLs are scoped per project.
func New(c client.Client, defaultBucketID, endpoint, projectID string) *Service {
	return &Service{
		sdk:             storage.New(c),
		defaultBucketID: defaultBucketID,
		endpoint:        endpoint,
		projectID:       projectID,
	}
}

// Storage returns the underlying SDK storage service.
func (s *Service) Storage() *storage.Storage {
	return s.sdk
}

// DefaultBucketID returns the configured default bucket.
func (s *Service) DefaultBucketID() string {
	return s.defaultBucketID
}

// ErrNoEndpoint reports URL building without a configured endpoint.
var ErrNoEndpoint = errors.New("storage: endpoint not configured")
