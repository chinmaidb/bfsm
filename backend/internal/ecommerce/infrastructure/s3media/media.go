package s3media

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"schemeapp/backend/internal/ecommerce/application"
)

type Adapter struct {
	Client    *s3.Client
	Presigner *s3.PresignClient
	Bucket    string
}

func (a Adapter) PresignProductImageUpload(ctx context.Context, productID, fileName, contentType string) (application.PresignedUpload, error) {
	if a.Presigner == nil || a.Bucket == "" {
		return application.PresignedUpload{}, errors.New("S3 storage is not configured")
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	ext := strings.ToLower(filepath.Ext(filepath.Base(fileName)))
	if ext == "" {
		ext = ".jpg"
	}
	key := fmt.Sprintf("ecommerce/products/%s/%s%s", productID, hex.EncodeToString(b), ext)
	ct := strings.TrimSpace(contentType)
	if ct == "" {
		ct = "image/jpeg"
	}
	req, err := a.Presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(a.Bucket),
		Key:         aws.String(key),
		ContentType: aws.String(ct),
	}, s3.WithPresignExpires(15*time.Minute))
	if err != nil {
		return application.PresignedUpload{}, err
	}
	pubURL, _ := a.PresignProductImageURL(ctx, key)
	return application.PresignedUpload{
		UploadURL: req.URL,
		ObjectKey: key,
		PublicURL: pubURL,
	}, nil
}

func (a Adapter) PresignProductImageURL(ctx context.Context, objectKey string) (string, error) {
	if a.Presigner == nil || a.Bucket == "" || strings.TrimSpace(objectKey) == "" {
		return "", nil
	}
	req, err := a.Presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(a.Bucket),
		Key:    aws.String(objectKey),
	}, s3.WithPresignExpires(6*time.Hour))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

func (a Adapter) DeleteObject(ctx context.Context, objectKey string) error {
	if a.Client == nil || a.Bucket == "" || strings.TrimSpace(objectKey) == "" {
		return nil
	}
	_, err := a.Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(a.Bucket),
		Key:    aws.String(objectKey),
	})
	return err
}
