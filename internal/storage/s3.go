package storage

import (
	"context"
	"fmt"
	"io"
	"strings"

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
// Cloudflare R2, MinIO, and similar. Deliberately NO ACL header on upload
// (R2 rejects ACLs; S3 buckets with Object Ownership enforced do too) —
// public readability comes from bucket-level configuration, documented in
// docs/storage.md. No presigning, no versioning, no other AWS-only features.
type S3 struct {
	client *s3.Client
	bucket string
	public string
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
	return &S3{
		client: s3.NewFromConfig(awsCfg, opts...),
		bucket: cfg.Bucket,
		public: strings.TrimSuffix(cfg.PublicURL, "/"),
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
