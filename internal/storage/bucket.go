package storage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
)

// cleanupTimeout bounds the removal of the test object, which also happens
// after the caller gave up.
const cleanupTimeout = 10 * time.Second

// InitBucket creates the bucket when it is missing, closes it to anonymous
// requests and lets only pages of origin transfer objects. It keeps the objects
// and can run again at any time. It fails when a stranger could still read.
//
// originSet is false when the store has no cross-origin rules per bucket, as
// MinIO. The bucket is private then too, but only the operator can allow origin,
// in the settings of the store.
func (s *Store) InitBucket(ctx context.Context, origin string) (originSet bool, err error) {
	if err := s.createBucket(ctx); err != nil {
		return false, fmt.Errorf("create bucket: %w", err)
	}
	if err := s.blockPublicAccess(ctx); err != nil {
		return false, fmt.Errorf("block public access: %w", err)
	}
	err = s.allowOrigin(ctx, origin)
	originSet = err == nil
	if err != nil && statusOf(err) != http.StatusNotImplemented {
		return false, fmt.Errorf("set cross-origin rule: %w", err)
	}
	if err := s.CheckPrivate(ctx); err != nil {
		return false, fmt.Errorf("check privacy: %w", err)
	}
	return originSet, nil
}

func (s *Store) createBucket(ctx context.Context) error {
	_, err := s.server.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.bucket})
	if _, missing := errors.AsType[*types.NotFound](err); !missing {
		return err
	}
	input := &s3.CreateBucketInput{Bucket: &s.bucket}
	// S3 rejects its default region as an explicit location.
	if region := s.server.Options().Region; region != "us-east-1" {
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{LocationConstraint: types.BucketLocationConstraint(region)}
	}
	_, err = s.server.CreateBucket(ctx, input)
	if _, exists := errors.AsType[*types.BucketAlreadyOwnedByYou](err); exists {
		return nil // Another run created it in the meantime.
	}
	return err
}

// blockPublicAccess overrides every policy and access list that would open the
// bucket. Some stores lack this operation. They are accepted without a bucket
// policy only: it can open a part of the bucket that CheckPrivate does not see,
// and removing it is the operator's decision.
func (s *Store) blockPublicAccess(ctx context.Context) error {
	_, err := s.server.PutPublicAccessBlock(ctx, &s3.PutPublicAccessBlockInput{
		Bucket: &s.bucket,
		PublicAccessBlockConfiguration: &types.PublicAccessBlockConfiguration{
			BlockPublicAcls: aws.Bool(true), IgnorePublicAcls: aws.Bool(true),
			BlockPublicPolicy: aws.Bool(true), RestrictPublicBuckets: aws.Bool(true),
		},
	})
	if err == nil || !unsupported(err) {
		return err
	}
	if _, err := s.server.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: &s.bucket}); err == nil {
		return errors.New("the store does not support it, so remove the bucket policy and run this again")
	} else if statusOf(err) != http.StatusNotFound && !unsupported(err) {
		return err
	}
	return nil
}

func (s *Store) allowOrigin(ctx context.Context, origin string) error {
	_, err := s.server.PutBucketCors(ctx, &s3.PutBucketCorsInput{
		Bucket: &s.bucket,
		CORSConfiguration: &types.CORSConfiguration{CORSRules: []types.CORSRule{{
			AllowedOrigins: []string{origin},
			AllowedMethods: []string{http.MethodGet, http.MethodPut},
			AllowedHeaders: []string{"*"},
		}}},
	})
	return err
}

// CheckPrivate stores an object, tries to read it without credentials and
// removes it.
func (s *Store) CheckPrivate(ctx context.Context) (err error) {
	key := "privacy-check-" + uuid.NewString()
	if _, err := s.server.PutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &key, Body: strings.NewReader("private")}); err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		_, deleteErr := s.server.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &key})
		err = errors.Join(err, deleteErr)
	}()
	object, err := s.anonymous.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if err == nil {
		object.Body.Close()
		return errors.New("anyone can read its objects: remove the policy or access list that allows it")
	}
	if status := statusOf(err); status != http.StatusForbidden && status != http.StatusUnauthorized {
		return err
	}
	return nil
}

// unsupported reports whether the store lacks the operation that returned err.
func unsupported(err error) bool {
	status := statusOf(err)
	return status == http.StatusNotImplemented || status == http.StatusMethodNotAllowed
}

// statusOf returns the HTTP status that caused err, or 0 without a response.
func statusOf(err error) int {
	if response, ok := errors.AsType[*awshttp.ResponseError](err); ok {
		return response.HTTPStatusCode()
	}
	return 0
}
