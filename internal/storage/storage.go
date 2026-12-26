// Package storage keeps private files in an S3-compatible object store. The
// server reaches the store at one address and browsers at another; browsers
// transfer the bytes themselves through signed links.
package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"grindstone/internal/conf"
)

// MaxDownloadLifetime is the longest a signed download link may work, so
// access that was revoked ends soon after.
const MaxDownloadLifetime = 60 * time.Second

// MaxUploadLifetime is the longest a signed upload link may work. The store
// checks a link when the request starts, so this has to cover the wait before a
// transfer, not the transfer itself.
const MaxUploadLifetime = 5 * time.Minute

// Store is the configured bucket.
type Store struct {
	bucket string
	server *s3.Client
	// links signs for the public endpoint, whose host is part of the signature.
	links *s3.PresignClient
	// anonymous has no credentials, to see what a stranger can read.
	anonymous *s3.Client
}

// New returns the store that cfg describes, which must pass
// conf.Config.ValidateStorage. It does not connect.
func New(cfg *conf.Config) *Store {
	keys := credentials.NewStaticCredentialsProvider(cfg.StorageAccessKey, cfg.StorageSecretKey, "")
	return &Store{
		bucket:    cfg.StorageBucket,
		server:    newClient(cfg, cfg.StorageEndpoint, keys),
		links:     s3.NewPresignClient(newClient(cfg, cfg.StoragePublicEndpoint, keys)),
		anonymous: newClient(cfg, cfg.StorageEndpoint, aws.AnonymousCredentials{}),
	}
}

func newClient(cfg *conf.Config, endpoint string, keys aws.CredentialsProvider) *s3.Client {
	return s3.New(s3.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       cfg.StorageRegion,
		Credentials:  keys,
		// The bucket is in the path, so the store needs no host name per bucket.
		UsePathStyle: true,
		// The optional checksums are an AWS extension that other stores may
		// refuse, and a link would carry the checksum of an empty body.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
}

// SignUpload returns a link that stores the body of a PUT request as key for
// lifetime, at most MaxUploadLifetime. Anyone who has the link can use it.
func (s *Store) SignUpload(ctx context.Context, key string, lifetime time.Duration) (string, error) {
	if err := checkLifetime(lifetime); err != nil {
		return "", err
	}
	if lifetime > MaxUploadLifetime {
		return "", fmt.Errorf("an upload link may last %s at most, not %s", MaxUploadLifetime, lifetime)
	}
	request, err := s.links.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &key}, s3.WithPresignExpires(lifetime))
	if err != nil {
		return "", fmt.Errorf("sign upload: %w", err)
	}
	return request.URL, nil
}

// SignDownload returns a link that reads key with a GET request for lifetime,
// at most MaxDownloadLifetime. Anyone who has the link can use it. It does not
// check that the object exists.
func (s *Store) SignDownload(ctx context.Context, key string, lifetime time.Duration) (string, error) {
	if err := checkLifetime(lifetime); err != nil {
		return "", err
	}
	if lifetime > MaxDownloadLifetime {
		return "", fmt.Errorf("a download link may last %s at most, not %s", MaxDownloadLifetime, lifetime)
	}
	request, err := s.links.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key}, s3.WithPresignExpires(lifetime))
	if err != nil {
		return "", fmt.Errorf("sign download: %w", err)
	}
	return request.URL, nil
}

// checkLifetime rejects what a link cannot express: it counts whole seconds.
func checkLifetime(lifetime time.Duration) error {
	if lifetime < time.Second || lifetime%time.Second != 0 {
		return fmt.Errorf("a link lasts whole seconds, not %s", lifetime)
	}
	return nil
}
