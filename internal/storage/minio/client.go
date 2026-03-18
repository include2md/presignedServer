package minio

import (
	"context"
	"fmt"
	"net/url"
	"time"

	minioSDK "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	inner *minioSDK.Client
}

func New(endpoint, accessKey, secretKey string, useSSL bool) (*Client, error) {
	client, err := minioSDK.New(endpoint, &minioSDK.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("new minio client: %w", err)
	}
	return &Client{inner: client}, nil
}

func (c *Client) PresignPutObject(ctx context.Context, bucket, objectKey, contentType string, expire time.Duration) (*url.URL, error) {
	u, err := c.inner.PresignedPutObject(ctx, bucket, objectKey, expire)
	if err != nil {
		return nil, err
	}
	_ = contentType
	return u, nil
}

func (c *Client) StatObject(ctx context.Context, bucket, objectKey string) (int64, error) {
	stat, err := c.inner.StatObject(ctx, bucket, objectKey, minioSDK.StatObjectOptions{})
	if err != nil {
		return 0, err
	}
	return stat.Size, nil
}
