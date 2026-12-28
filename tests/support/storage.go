package support

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// The keys have the form that make setup generates: 20 and 40 hexadecimal digits.
const (
	storageAccessKey = "7c1e94b0a35d28f6e013"
	storageSecretKey = "e4a19d5c70b83f26a1d94e07c5b6f8023d7e91ac"
	storageRegion    = "eu-central-1"
)

// Storage is an object store without a bucket that lives as long as one test.
type Storage struct {
	// Container runs the store. Pause it to simulate an outage.
	Container tc.Container
	// Env holds the settings that point the application at the store, for Bucket.
	Env map[string]string
	// SecretKey must not appear in anything that the application says.
	SecretKey string
	Bucket    string
	// Operator reaches the store with the permanent keys, past the application.
	Operator *s3.Client
}

// StartStorage starts the object store that the Compose files pin and removes it when t
// ends. Run make storage-init with Env to create the bucket.
func StartStorage(t *testing.T) Storage {
	t.Helper()
	store, err := tc.Run(t.Context(), Image(t, "rustfs"), tc.WithExposedPorts("9000/tcp"),
		tc.WithEnv(map[string]string{"RUSTFS_ACCESS_KEY": storageAccessKey, "RUSTFS_SECRET_KEY": storageSecretKey,
			"RUSTFS_REGION": storageRegion, "RUSTFS_CONSOLE_ENABLE": "false", "RUSTFS_OBS_LOG_DIRECTORY": ""}),
		tc.WithWaitStrategy(wait.ForHTTP("/health/ready").WithPort("9000/tcp")))
	tc.CleanupContainer(t, store)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := store.PortEndpoint(t.Context(), "9000/tcp", "http")
	if err != nil {
		t.Fatal(err)
	}
	const bucket = "grindstone-files"
	return Storage{Container: store, SecretKey: storageSecretKey, Bucket: bucket,
		Env: map[string]string{"STORAGE_ENDPOINT": endpoint, "STORAGE_PUBLIC_ENDPOINT": endpoint, "STORAGE_REGION": storageRegion,
			"STORAGE_BUCKET": bucket, "STORAGE_ACCESS_KEY": storageAccessKey, "STORAGE_SECRET_KEY": storageSecretKey},
		Operator: s3.New(s3.Options{BaseEndpoint: aws.String(endpoint), Region: storageRegion, UsePathStyle: true,
			Credentials: credentials.NewStaticCredentialsProvider(storageAccessKey, storageSecretKey, "")})}
}
