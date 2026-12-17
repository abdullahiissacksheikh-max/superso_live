// Package s3 implements the storage Provider interface for AWS S3 and
// S3-compatible object storage services (Contabo, MinIO, etc.).
// Credentials are injected at construction time and never read from the
// process environment. Path-style addressing is supported via UsePathStyle.
package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	storageprovider "superso.io/core/internal/modules/storage/provider"
	"superso.io/core/internal/netguard"
)

// Config holds S3 connection credentials and addressing options.
type Config struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	// Endpoint is the base URL for S3-compatible providers.
	// Example: "https://eu2.contabostorage.com" for Contabo EU2.
	// Leave empty to use standard AWS S3 endpoints.
	Endpoint string
	// UsePathStyle enables path-style requests (required for Contabo, MinIO, etc.).
	// Virtual-hosted-style (the AWS default) requires DNS per bucket.
	UsePathStyle bool
	// SignedURLExpiry is the default expiry for signed URLs; defaults to 1h if zero.
	SignedURLExpiry time.Duration
	// AllowPrivateEndpoint permits a custom Endpoint that resolves to a
	// loopback or private address (local MinIO, in-cluster storage).
	AllowPrivateEndpoint bool
}

// Provider is the production S3 implementation of storageprovider.Provider.
type Provider struct {
	cfg     Config
	client  *s3.Client
	presign *s3.PresignClient
}

// New creates an S3 provider from the given config.
// The S3 client is configured eagerly; IsConfigured() must return true for
// Upload/Delete/GenerateSignedURL to succeed.
func New(cfg Config) *Provider {
	p := &Provider{cfg: cfg}
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" && cfg.Region != "" {
		p.client, p.presign = buildClient(cfg)
	}
	return p
}

func buildClient(cfg Config) (*s3.Client, *s3.PresignClient) {
	creds := credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")
	opts := []func(*s3.Options){
		func(o *s3.Options) {
			o.Region = cfg.Region
			o.Credentials = creds
			o.UsePathStyle = cfg.UsePathStyle
		},
	}
	if cfg.Endpoint != "" {
		opts = append(opts, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
			if !cfg.AllowPrivateEndpoint {
				o.HTTPClient = awshttp.NewBuildableClient().WithDialerOptions(func(d *net.Dialer) {
					d.Control = netguard.PublicAddressOnly
				})
			}
		})
	}
	client := s3.New(s3.Options{}, opts...)
	return client, s3.NewPresignClient(client)
}

// ── Interface ─────────────────────────────────────────────────────────────────

func (p *Provider) Name() string { return "s3" }

func (p *Provider) IsConfigured() bool {
	return p.cfg.Region != "" && p.cfg.Bucket != "" &&
		p.cfg.AccessKeyID != "" && p.cfg.SecretAccessKey != ""
}

func (p *Provider) ValidateConfig() error {
	var missing []string
	if p.cfg.Region == "" {
		missing = append(missing, "region")
	}
	if p.cfg.Bucket == "" {
		missing = append(missing, "bucket")
	}
	if p.cfg.AccessKeyID == "" {
		missing = append(missing, "access_key_id")
	}
	if p.cfg.SecretAccessKey == "" {
		missing = append(missing, "secret_access_key")
	}
	if len(missing) > 0 {
		return fmt.Errorf("s3: required fields missing: %s", strings.Join(missing, ", "))
	}
	return nil
}

// Upload streams the file body to S3. The object key is derived from the
// Folder and FileName fields. IsPublic controls the object ACL; private is
// the default and is preferred (use signed URLs for delivery).
func (p *Provider) Upload(ctx context.Context, req storageprovider.UploadRequest) (*storageprovider.UploadResult, error) {
	if p.client == nil {
		return nil, errors.New("s3: provider not initialised")
	}

	key := objectKey(req.Folder, req.FileName)

	if req.Size > multipartThreshold {
		return p.uploadParts(ctx, key, req)
	}

	body, size, err := readAll(req.Body, req.Size)
	if err != nil {
		return nil, fmt.Errorf("s3: read body: %w", err)
	}

	input := &s3.PutObjectInput{
		Bucket:        aws.String(p.cfg.Bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(body),
		ContentType:   aws.String(req.MimeType),
		ContentLength: aws.Int64(size),
	}
	if req.IsPublic {
		input.ACL = s3types.ObjectCannedACLPublicRead
	}

	_, err = p.client.PutObject(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("s3: PutObject %s: %w", key, mapAWSError(err))
	}

	providerURL := p.objectURL(key)
	return &storageprovider.UploadResult{
		ProviderID:  key,
		ProviderURL: providerURL,
		CDNURL:      providerURL,
		Bytes:       size,
		Format:      formatFromMIME(req.MimeType),
	}, nil
}

const (
	// Larger bodies are sent in parts so they are never held in memory whole.
	multipartThreshold = 64 << 20
	partSize           = 16 << 20
)

// uploadParts streams a large body as a multipart upload, holding one part at
// a time. A failed upload is aborted so no hidden parts are billed.
func (p *Provider) uploadParts(ctx context.Context, key string, req storageprovider.UploadRequest) (*storageprovider.UploadResult, error) {
	create := &s3.CreateMultipartUploadInput{Bucket: aws.String(p.cfg.Bucket), Key: aws.String(key), ContentType: aws.String(req.MimeType)}
	if req.IsPublic {
		create.ACL = s3types.ObjectCannedACLPublicRead
	}
	upload, err := p.client.CreateMultipartUpload(ctx, create)
	if err != nil {
		return nil, fmt.Errorf("s3: start multipart %s: %w", key, mapAWSError(err))
	}
	abort := func() {
		if _, err := p.client.AbortMultipartUpload(context.WithoutCancel(ctx), &s3.AbortMultipartUploadInput{
			Bucket: aws.String(p.cfg.Bucket), Key: aws.String(key), UploadId: upload.UploadId}); err != nil {
			slog.Warn("s3: multipart upload not aborted", "key", key, "error", err)
		}
	}
	var parts []s3types.CompletedPart
	var total int64
	buf := make([]byte, partSize)
	for number := int32(1); ; number++ {
		n, readErr := io.ReadFull(req.Body, buf)
		if n > 0 {
			out, err := p.client.UploadPart(ctx, &s3.UploadPartInput{Bucket: aws.String(p.cfg.Bucket), Key: aws.String(key),
				UploadId: upload.UploadId, PartNumber: aws.Int32(number), Body: bytes.NewReader(buf[:n])})
			if err != nil {
				abort()
				return nil, fmt.Errorf("s3: upload part of %s: %w", key, mapAWSError(err))
			}
			parts = append(parts, s3types.CompletedPart{ETag: out.ETag, PartNumber: aws.Int32(number)})
			total += int64(n)
		}
		if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrUnexpectedEOF) {
			break
		}
		if readErr != nil {
			abort()
			return nil, fmt.Errorf("s3: read body: %w", readErr)
		}
	}
	if total != req.Size {
		abort()
		return nil, fmt.Errorf("s3: body has %d bytes, %d were declared", total, req.Size)
	}
	if _, err := p.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{Bucket: aws.String(p.cfg.Bucket),
		Key: aws.String(key), UploadId: upload.UploadId, MultipartUpload: &s3types.CompletedMultipartUpload{Parts: parts}}); err != nil {
		abort()
		return nil, fmt.Errorf("s3: complete multipart %s: %w", key, mapAWSError(err))
	}
	url := p.objectURL(key)
	return &storageprovider.UploadResult{ProviderID: key, ProviderURL: url, CDNURL: url, Bytes: total, Format: formatFromMIME(req.MimeType)}, nil
}

// Delete removes an object by its provider-assigned key.
func (p *Provider) Delete(ctx context.Context, providerID string) error {
	if p.client == nil {
		return errors.New("s3: provider not initialised")
	}
	_, err := p.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(p.cfg.Bucket),
		Key:    aws.String(providerID),
	})
	if err != nil {
		return fmt.Errorf("s3: DeleteObject %s: %w", providerID, mapAWSError(err))
	}
	return nil
}

// Open streams a stored object.
func (p *Provider) Open(ctx context.Context, providerID string) (io.ReadCloser, error) {
	if p.client == nil {
		return nil, errors.New("s3: provider not initialised")
	}
	out, err := p.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.cfg.Bucket),
		Key:    aws.String(providerID),
	})
	if err != nil {
		return nil, fmt.Errorf("s3: GetObject %s: %w", providerID, mapAWSError(err))
	}
	return out.Body, nil
}

// GetURL returns the canonical URL for a stored object (unauthenticated/public).
// For private buckets, callers should use GenerateSignedURL instead.
func (p *Provider) GetURL(providerID string, _ ...string) string {
	if providerID == "" {
		return ""
	}
	return p.objectURL(providerID)
}

// GenerateSignedURL creates a time-limited presigned GET URL for a private object.
func (p *Provider) GenerateSignedURL(ctx context.Context, providerID string, opts storageprovider.SignedURLOptions) (string, error) {
	if p.presign == nil {
		return "", errors.New("s3: provider not initialised")
	}
	expiry := opts.Expiry
	if expiry <= 0 {
		expiry = p.signedURLExpiry()
	}
	req, err := p.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.cfg.Bucket),
		Key:    aws.String(providerID),
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", fmt.Errorf("s3: presign %s: %w", providerID, err)
	}
	return req.URL, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (p *Provider) objectURL(key string) string {
	if p.cfg.Endpoint != "" && p.cfg.UsePathStyle {
		base := strings.TrimRight(p.cfg.Endpoint, "/")
		return fmt.Sprintf("%s/%s/%s", base, p.cfg.Bucket, key)
	}
	if p.cfg.Endpoint != "" {
		base := strings.TrimRight(p.cfg.Endpoint, "/")
		return fmt.Sprintf("%s/%s", base, key)
	}
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", p.cfg.Bucket, p.cfg.Region, key)
}

func (p *Provider) signedURLExpiry() time.Duration {
	if p.cfg.SignedURLExpiry > 0 {
		return p.cfg.SignedURLExpiry
	}
	return time.Hour
}

// objectKey joins folder and filename into a canonical S3 object key.
func objectKey(folder, fileName string) string {
	folder = strings.Trim(folder, "/")
	fileName = strings.TrimLeft(fileName, "/")
	if folder == "" {
		return fileName
	}
	return folder + "/" + fileName
}

// readAll buffers a reader, returning the bytes and their length.
// When hintSize > 0 the buffer is pre-allocated with that capacity.
func readAll(r io.Reader, hintSize int64) ([]byte, int64, error) {
	if r == nil {
		return nil, 0, errors.New("s3: nil body")
	}
	var buf bytes.Buffer
	if hintSize > 0 {
		buf.Grow(int(hintSize))
	}
	n, err := io.Copy(&buf, r)
	if err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), n, nil
}

// formatFromMIME returns a short format string from a MIME content type.
func formatFromMIME(mime string) string {
	parts := strings.SplitN(mime, "/", 2)
	if len(parts) == 2 {
		ext := strings.SplitN(parts[1], ";", 2)[0]
		return strings.TrimSpace(ext)
	}
	return ""
}

// mapAWSError translates AWS API errors to cleaner messages that do not expose
// internal SDK types to callers.
func mapAWSError(err error) error {
	if err == nil {
		return nil
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return fmt.Errorf("%s: %s", apiErr.ErrorCode(), apiErr.ErrorMessage())
	}
	return err
}
