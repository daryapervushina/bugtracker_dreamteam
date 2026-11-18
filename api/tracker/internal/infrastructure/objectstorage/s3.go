package objectstorage

import (
	"context"
	"io"

	"bugtracker/tracker/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3 struct {
	client *s3.Client
	bucket string
}

func New(endpoint, region, bucket, access, secret string) *S3 {
	cfg := aws.Config{
		Region:                     region,
		Credentials:                credentials.NewStaticCredentialsProvider(access, secret, ""),
		RetryMaxAttempts:           2,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	}
	return &S3{
		bucket: bucket,
		client: s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}),
	}
}

func failure(err error) error {
	if err == nil {
		return nil
	}

	return &domain.Error{
		Code:    "storage_unavailable",
		Message: "Файловое хранилище временно недоступно",
		Cause:   err,
	}
}

func (s *S3) Put(ctx context.Context, key, media string, body io.Reader, size int64) error {
	_, e := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(media),
		ContentLength: aws.Int64(size),
		Body:          body,
	})
	return failure(e)
}

func (s *S3) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	v, e := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if e != nil {
		return nil, failure(e)
	}

	return v.Body, nil
}

func (s *S3) Delete(ctx context.Context, key string) error {
	_, e := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	return failure(e)
}

func (s *S3) Ready(ctx context.Context) error {
	_, e := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.bucket)})
	return failure(e)
}
