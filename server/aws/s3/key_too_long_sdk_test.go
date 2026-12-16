// key_too_long_sdk_test.go: real aws-sdk-go-v2 tests for S3's 1024-byte
// object key limit on PutObject, CopyObject and CreateMultipartUpload.
package s3_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestSDKObjectKeyTooLong(t *testing.T) {
	client := newSDKClient(t)
	ctx := context.Background()

	mustCreateBucket(t, client, "keys")

	longKey := strings.Repeat("k", 1025)
	maxKey := strings.Repeat("k", 1024)

	_, err := client.PutObject(ctx, &awss3.PutObjectInput{
		Bucket: aws.String("keys"), Key: aws.String(longKey), Body: bytes.NewReader([]byte("x")),
	})
	requireAPIError(t, err, 400, "KeyTooLongError")

	if _, err := client.PutObject(ctx, &awss3.PutObjectInput{
		Bucket: aws.String("keys"), Key: aws.String(maxKey), Body: bytes.NewReader([]byte("x")),
	}); err != nil {
		t.Fatalf("PutObject with a 1024-byte key: %v", err)
	}

	_, err = client.CopyObject(ctx, &awss3.CopyObjectInput{
		Bucket: aws.String("keys"), Key: aws.String(longKey), CopySource: aws.String("keys/" + maxKey),
	})
	requireAPIError(t, err, 400, "KeyTooLongError")

	_, err = client.CreateMultipartUpload(ctx, &awss3.CreateMultipartUploadInput{
		Bucket: aws.String("keys"), Key: aws.String(longKey),
	})
	requireAPIError(t, err, 400, "KeyTooLongError")

	if _, err := client.HeadObject(ctx, &awss3.HeadObjectInput{
		Bucket: aws.String("keys"), Key: aws.String(maxKey),
	}); err != nil {
		t.Fatalf("HeadObject on the 1024-byte key: %v", err)
	}
}
