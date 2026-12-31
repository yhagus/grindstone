// Package storage keeps private files in an S3-compatible object store. The
// server reaches the store at one address and browsers at another; browsers
// transfer the bytes themselves through signed links.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
)

// MaxDownloadLifetime is the longest a signed download link may work, so
// access that was revoked ends soon after.
const MaxDownloadLifetime = 60 * time.Second

// MaxUploadLifetime is the longest a signed upload link may work. The store
// checks a link when the request starts, so this has to cover the wait before a
// transfer, not the transfer itself.
const MaxUploadLifetime = 5 * time.Minute

// Store is the configured bucket. It implements biz.FileStore and biz.ObjectCleaner.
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
// lifetime, at most MaxUploadLifetime. The store refuses another Content-Type or
// Content-Length than those of content. Anyone who has the link can use it.
func (s *Store) SignUpload(ctx context.Context, key string, content biz.FileContent, lifetime time.Duration) (string, error) {
	if err := checkLifetime(lifetime); err != nil {
		return "", err
	}
	if lifetime > MaxUploadLifetime {
		return "", fmt.Errorf("an upload link may last %s at most, not %s", MaxUploadLifetime, lifetime)
	}
	request, err := s.links.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &key,
		ContentType: &content.Type, ContentLength: &content.Size}, s3.WithPresignExpires(lifetime))
	if err != nil {
		return "", fmt.Errorf("sign upload: %w", err)
	}
	return request.URL, nil
}

// SignDownload returns a link that reads key with a GET request for lifetime, at most
// MaxDownloadLifetime. The browser saves the bytes under name, as contentType, and neither it
// nor a proxy keeps the answer. Anyone who has the link can use it. It does not check that the
// object exists.
func (s *Store) SignDownload(ctx context.Context, key, name, contentType string, lifetime time.Duration) (string, error) {
	if err := checkLifetime(lifetime); err != nil {
		return "", err
	}
	if lifetime > MaxDownloadLifetime {
		return "", fmt.Errorf("a download link may last %s at most, not %s", MaxDownloadLifetime, lifetime)
	}
	request, err := s.links.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key, ResponseContentType: &contentType,
		ResponseContentDisposition: aws.String(savedAs(name)), ResponseCacheControl: aws.String("private, no-store")}, s3.WithPresignExpires(lifetime))
	if err != nil {
		return "", fmt.Errorf("sign download: %w", err)
	}
	return request.URL, nil
}

// savedAs returns the Content-Disposition of RFC 6266 that saves a file under name. Clients
// that do not know the encoding of RFC 8187 get a name in ASCII without the characters that
// they read differently.
func savedAs(name string) string {
	plain := strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' || strings.ContainsRune(`"\%`, r) {
			return '_'
		}
		return r
	}, name)
	var encoded strings.Builder
	for _, b := range []byte(name) {
		if 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || strings.IndexByte("!#$&+-.^_`|~", b) >= 0 {
			encoded.WriteByte(b)
		} else {
			fmt.Fprintf(&encoded, "%%%02X", b)
		}
	}
	return `attachment; filename="` + plain + `"; filename*=UTF-8''` + encoded.String()
}

// checkLifetime rejects what a link cannot express: it counts whole seconds.
func checkLifetime(lifetime time.Duration) error {
	if lifetime < time.Second || lifetime%time.Second != 0 {
		return fmt.Errorf("a link lasts whole seconds, not %s", lifetime)
	}
	return nil
}

// Put stores body as key, with its type.
func (s *Store) Put(ctx context.Context, key, contentType string, body []byte) error {
	if _, err := s.server.PutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &key, ContentType: &contentType, Body: bytes.NewReader(body)}); err != nil {
		return fmt.Errorf("put object: %w", withoutURL(err))
	}
	return nil
}

// Stat describes the object under key, or returns biz.NotFound.
func (s *Store) Stat(ctx context.Context, key string) (biz.StoredObject, error) {
	head, err := s.server.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &s.bucket, Key: &key})
	if statusOf(err) == http.StatusNotFound {
		return biz.StoredObject{}, biz.NotFound
	}
	if err != nil {
		return biz.StoredObject{}, fmt.Errorf("stat object: %w", withoutURL(err))
	}
	return biz.StoredObject{Content: biz.FileContent{Type: aws.ToString(head.ContentType), Size: aws.ToInt64(head.ContentLength)}, Version: aws.ToString(head.ETag)}, nil
}

// Copy stores the bytes under from as to as well, with their type. It returns biz.NotFound
// when from no longer holds that version.
func (s *Store) Copy(ctx context.Context, from, version, to string) error {
	// The header holds an escaped path.
	source := url.PathEscape(s.bucket) + "/" + (&url.URL{Path: from}).EscapedPath()
	_, err := s.server.CopyObject(ctx, &s3.CopyObjectInput{Bucket: &s.bucket, Key: &to, CopySource: &source, CopySourceIfMatch: &version})
	if status := statusOf(err); status == http.StatusNotFound || status == http.StatusPreconditionFailed {
		return biz.NotFound
	}
	if err != nil {
		return fmt.Errorf("copy object: %w", withoutURL(err))
	}
	return nil
}

// Read implements biz.FileReader.
func (s *Store) Read(ctx context.Context, key string, limit int64) ([]byte, error) {
	object, err := s.server.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if statusOf(err) == http.StatusNotFound {
		return nil, biz.NotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read object: %w", withoutURL(err))
	}
	defer object.Body.Close()
	body, err := io.ReadAll(io.LimitReader(object.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read object: %w", withoutURL(err))
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("read object: more than %d bytes", limit)
	}
	return body, nil
}

// Delete removes the object under key, if there is one.
func (s *Store) Delete(ctx context.Context, key string) error {
	if _, err := s.server.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &key}); err != nil {
		return fmt.Errorf("delete object: %w", withoutURL(err))
	}
	return nil
}

// List implements biz.ObjectCleaner. The store decides how much is on a page, 1000 objects at
// most.
func (s *Store) List(ctx context.Context, prefix, page string) ([]biz.ListedObject, string, error) {
	input := &s3.ListObjectsV2Input{Bucket: &s.bucket, Prefix: &prefix}
	if page != "" {
		input.ContinuationToken = &page
	}
	listed, err := s.server.ListObjectsV2(ctx, input)
	if err != nil {
		return nil, "", fmt.Errorf("list objects: %w", withoutURL(err))
	}
	objects := make([]biz.ListedObject, len(listed.Contents))
	for i, object := range listed.Contents {
		if object.LastModified == nil {
			return nil, "", errors.New("list objects: the store does not tell the age of an object")
		}
		objects[i] = biz.ListedObject{Key: aws.ToString(object.Key), StoredAt: *object.LastModified}
	}
	if !aws.ToBool(listed.IsTruncated) {
		return objects, "", nil
	}
	next := aws.ToString(listed.NextContinuationToken)
	if next == "" || next == page {
		return nil, "", errors.New("list objects: the store does not continue its listing")
	}
	return objects, next, nil
}

// withoutURL returns what lies below the address of a request that got no answer, and any
// other error as it is. The log has no use for the address.
func withoutURL(err error) error {
	if request, ok := errors.AsType[*url.Error](err); ok {
		return request.Err
	}
	return err
}

// OpenObject streams a confirmed object for backup. The caller closes the body.
func (s *Store) OpenObject(ctx context.Context, key string) (io.ReadCloser, string, error) {
	object, err := s.server.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if err != nil {
		return nil, "", withoutURL(err)
	}
	return object.Body, aws.ToString(object.ContentType), nil
}

// RestoreObject writes an archived object only if its key is still unused.
func (s *Store) RestoreObject(ctx context.Context, key, contentType string, body io.ReadSeeker) error {
	_, err := s.server.PutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &key, ContentType: &contentType, Body: body, IfNoneMatch: aws.String("*")})
	return err
}
