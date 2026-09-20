package storage

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Config carries the resolved storage configuration.
type S3Config struct {
	Endpoint  string // custom endpoint (R2/MinIO) or "" for real AWS
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	PublicURL string // base URL objects are publicly served from
}

// S3 is the production Storage implementation. Provider-agnostic by design:
// custom endpoint + forced path-style addressing work against AWS S3,
// Cloudflare R2, Backblaze B2, MinIO, and similar. Deliberately NO ACL header
// on upload (R2 rejects ACLs; S3 buckets with Object Ownership enforced do
// too) — public readability comes from bucket-level configuration, documented
// in docs/storage.md. Stage-15 adds GET presigning so a PRIVATE bucket can
// serve media (no public base URL configured); no other AWS-only features.
type S3 struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	public  string
}

// NewS3 builds the client. Empty bucket is a programmer error here — callers
// wire Disabled instead when unconfigured.
func NewS3(cfg S3Config) (*S3, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("storage bucket is required")
	}
	region := cfg.Region
	if region == "" {
		region = "auto"
	}
	awsCfg := aws.Config{
		Region:      region,
		Credentials: credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
	}
	opts := []func(*s3.Options){
		func(o *s3.Options) { o.UsePathStyle = true },
	}
	if strings.TrimSpace(cfg.Endpoint) != "" {
		endpoint := strings.TrimSpace(cfg.Endpoint)
		opts = append(opts, func(o *s3.Options) {
			o.BaseEndpoint = &endpoint
		})
	}
	client := s3.NewFromConfig(awsCfg, opts...)
	return &S3{
		client:  client,
		presign: s3.NewPresignClient(client),
		bucket:  cfg.Bucket,
		public:  strings.TrimSuffix(cfg.PublicURL, "/"),
	}, nil
}

func (s *S3) Put(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	if _, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &s.bucket,
		Key:         &key,
		Body:        body,
		ContentType: &contentType,
	}); err != nil {
		return "", fmt.Errorf("storage put %s: %w", key, err)
	}
	return s.URL(key), nil
}

func (s *S3) Delete(ctx context.Context, key string) error {
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	}); err != nil {
		return fmt.Errorf("storage delete %s: %w", key, err)
	}
	return nil
}

func (s *S3) URL(key string) string {
	if s.public == "" {
		return key
	}
	return s.public + "/" + key
}

// SignedURL presigns a GET for key. The result carries SigV4 query parameters
// (X-Amz-Algorithm, X-Amz-Credential, X-Amz-Date, X-Amz-Expires,
// X-Amz-SignedHeaders, X-Amz-Signature) against the configured endpoint and
// path-style bucket, so it works unchanged for AWS S3, R2, B2, and MinIO.
// Purely local: no request is made to the storage provider.
func (s *S3) SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if key == "" {
		return "", fmt.Errorf("storage sign: empty key")
	}
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	}, func(o *s3.PresignOptions) {
		o.Expires = ttl
	})
	if err != nil {
		return "", fmt.Errorf("storage sign %s: %w", key, err)
	}
	return req.URL, nil
}
