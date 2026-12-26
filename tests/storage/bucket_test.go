package storage_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// publicPolicy lets anyone read every object of the bucket.
const publicPolicy = `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},` +
	`"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + bucket + `/*"]}]}`

// TestInitializeBucket prepares the bucket of an operator with make
// storage-init and reads the result as the operator and as a stranger.
func TestInitializeBucket(t *testing.T) {
	t.Chdir("../..")
	start(t, "")
	operator := operatorClient()

	out := run(t, true, "make", "storage-init")
	requireText(t, out, "The bucket grindstone-files is private.")
	requireNoSecret(t, "the output of storage-init", out)

	// An operator used the bucket before and opened it to everyone.
	if _, err := operator.PutObject(t.Context(), &s3.PutObjectInput{Bucket: aws.String(bucket), Key: aws.String("kept.txt"), Body: strings.NewReader("kept")}); err != nil {
		t.Fatal(err)
	}
	if _, err := operator.DeletePublicAccessBlock(t.Context(), &s3.DeletePublicAccessBlockInput{Bucket: aws.String(bucket)}); err != nil {
		t.Fatal(err)
	}
	if _, err := operator.PutBucketPolicy(t.Context(), &s3.PutBucketPolicyInput{Bucket: aws.String(bucket), Policy: aws.String(publicPolicy)}); err != nil {
		t.Fatal(err)
	}
	object := os.Getenv("STORAGE_ENDPOINT") + "/" + bucket + "/kept.txt"
	if status := anonymousStatus(t, object); status != 200 {
		t.Fatalf("anonymous read of a public bucket = %d, want 200", status)
	}

	for _, store := range []struct {
		name, reason string
		lacks        []string
	}{
		{"a policy", "remove the bucket policy", []string{"publicAccessBlock"}},
		{"readable objects", "anyone can read its objects", []string{"publicAccessBlock", "policy"}},
	} {
		t.Run("a store that cannot block public access is refused with "+store.name, func(t *testing.T) {
			t.Setenv("STORAGE_ENDPOINT", storeAnswering(t, http.StatusNotImplemented, store.lacks...))
			requireText(t, run(t, false, "make", "storage-init"), store.reason)
		})
	}
	t.Run("a second run closes an open bucket and keeps its objects", func(t *testing.T) {
		run(t, true, "make", "storage-init")
		if status := anonymousStatus(t, object); status != 403 {
			t.Errorf("anonymous read = %d, want 403", status)
		}
		if got := operatorRead(t, operator, "kept.txt"); got != "kept" {
			t.Errorf("kept.txt = %q, want %q", got, "kept")
		}
		listed, err := operator.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{Bucket: aws.String(bucket)})
		if err != nil {
			t.Fatal(err)
		}
		if len(listed.Contents) != 1 {
			t.Errorf("the bucket holds %d objects, want only kept.txt", len(listed.Contents))
		}
	})
	t.Run("a store without cross-origin rules leaves them to the operator", func(t *testing.T) {
		if _, err := operator.DeletePublicAccessBlock(t.Context(), &s3.DeletePublicAccessBlockInput{Bucket: aws.String(bucket)}); err != nil {
			t.Fatal(err)
		}
		if _, err := operator.PutBucketPolicy(t.Context(), &s3.PutBucketPolicyInput{Bucket: aws.String(bucket), Policy: aws.String(publicPolicy)}); err != nil {
			t.Fatal(err)
		}
		t.Setenv("WEB_APP_URL", "https://projects.acme.io/app")
		t.Setenv("STORAGE_ENDPOINT", storeAnswering(t, http.StatusNotImplemented, "cors"))
		out := run(t, true, "make", "storage-init")
		requireText(t, out, "The bucket grindstone-files is private.")
		requireText(t, out, "Warning: the store does not support cross-origin rules")
		requireText(t, out, "allow the origin https://projects.acme.io in the store")
		if status := anonymousStatus(t, object); status != 403 {
			t.Errorf("anonymous read = %d, want 403", status)
		}
	})
	t.Run("a store without cross-origin rules must still be private", func(t *testing.T) {
		if _, err := operator.DeletePublicAccessBlock(t.Context(), &s3.DeletePublicAccessBlockInput{Bucket: aws.String(bucket)}); err != nil {
			t.Fatal(err)
		}
		// The store of the operator keeps the policy, but does not tell.
		t.Setenv("STORAGE_ENDPOINT", storeAnswering(t, http.StatusNotImplemented, "cors", "publicAccessBlock", "policy"))
		requireText(t, run(t, false, "make", "storage-init"), "anyone can read its objects")
	})
	t.Run("a refused cross-origin rule is an error", func(t *testing.T) {
		t.Setenv("STORAGE_ENDPOINT", storeAnswering(t, http.StatusForbidden, "cors"))
		requireText(t, run(t, false, "make", "storage-init"), "set cross-origin rule")
	})
	t.Run("a wrong key is refused without being printed", func(t *testing.T) {
		const wrong = "0b7d3e9f1a5c8246d0e7b3f9a1c5d8240e6b7f93"
		t.Setenv("STORAGE_SECRET_KEY", wrong)
		out := run(t, false, "make", "storage-init")
		requireText(t, out, "storage-init failed")
		if strings.Contains(out, wrong) {
			t.Errorf("the output contains the secret key:\n%s", out)
		}
	})
	t.Run("missing keys are named", func(t *testing.T) {
		t.Setenv("STORAGE_ACCESS_KEY", "")
		t.Setenv("STORAGE_SECRET_KEY", "")
		requireText(t, run(t, false, "make", "storage-init"), "STORAGE_ACCESS_KEY")
	})
}

// operatorClient uses the root credentials, as an operator's own S3 tool does.
func operatorClient() *s3.Client {
	return s3.New(s3.Options{
		BaseEndpoint: aws.String(os.Getenv("STORAGE_ENDPOINT")), Region: "eu-central-1", UsePathStyle: true,
		Credentials: credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
	})
}

func operatorRead(t *testing.T, client *s3.Client, key string) string {
	t.Helper()
	object, err := client.GetObject(t.Context(), &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil {
		t.Fatal(err)
	}
	defer object.Body.Close()
	body, err := io.ReadAll(object.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// anonymousStatus reads address without any authorization.
func anonymousStatus(t *testing.T, address string) int {
	t.Helper()
	res, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

// storeAnswering returns the address of a store that answers status to the S3
// operations on the given subresources of a bucket and is otherwise the one at
// STORAGE_ENDPOINT.
func storeAnswering(t *testing.T, status int, subresources ...string) string {
	t.Helper()
	target, err := url.Parse(os.Getenv("STORAGE_ENDPOINT"))
	if err != nil {
		t.Fatal(err)
	}
	code := map[int]string{http.StatusNotImplemented: "NotImplemented", http.StatusForbidden: "AccessDenied"}[status]
	// The signature covers the Host header, which this keeps.
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Host = r.In.Host
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slices.ContainsFunc(subresources, r.URL.Query().Has) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "<Error><Code>"+code+"</Code></Error>")
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server.URL
}
