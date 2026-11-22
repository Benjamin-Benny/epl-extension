package publish

import (
	"bytes"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Config points at an S3-compatible bucket. For Cloudflare R2 the endpoint is
// https://<account-id>.r2.cloudflarestorage.com and the region is "auto".
type S3Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
}

// S3 publishes files as objects in an S3-compatible bucket.
type S3 struct {
	client *s3.Client
	bucket string
}

var _ Publisher = (*S3)(nil)

// NewS3 returns a publisher for the bucket in cfg.
func NewS3(cfg S3Config) *S3 {
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(cfg.Endpoint),
		Region:       cfg.Region,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		UsePathStyle: true,
		// Only send checksums the API requires; R2 does not support every algorithm the
		// SDK would add by default.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &S3{client: client, bucket: cfg.Bucket}
}

// Put uploads body to key path as JSON with the given Cache-Control. A single PUT
// replaces the object atomically.
func (p *S3) Put(ctx context.Context, path string, body []byte, cacheControl string) error {
	_, err := p.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(p.bucket),
		Key:           aws.String(path),
		Body:          bytes.NewReader(body),
		ContentLength: aws.Int64(int64(len(body))),
		ContentType:   aws.String("application/json"),
		CacheControl:  aws.String(cacheControl),
	})
	if err != nil {
		return fmt.Errorf("put s3://%s/%s: %w", p.bucket, path, err)
	}
	return nil
}
