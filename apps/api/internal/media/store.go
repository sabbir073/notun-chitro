package media

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	_ "golang.org/x/image/webp"

	"github.com/sabbir073/notun-chitro/apps/api/internal/secure"
)

type Store struct {
	Client *minio.Client
	Bucket string
}

func NewStore(endpoint, access, secret, bucket string, ssl bool) (*Store, error) {
	c, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(access, secret, ""), Secure: ssl, BucketLookup: minio.BucketLookupPath})
	if err != nil {
		return nil, err
	}
	s := &Store{Client: c, Bucket: bucket}
	ctx := context.Background()
	for i := 0; i < 30; i++ {
		exists, err := c.BucketExists(ctx, bucket)
		if err == nil {
			if !exists {
				if err := c.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
					return nil, err
				}
			}
			policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%s/*"]}]}`, bucket)
			_ = c.SetBucketPolicy(ctx, bucket, policy)
			return s, nil
		}
		slog.Warn("waiting for object storage", "err", err)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("object storage not reachable")
}

type Info struct {
	Key    string
	Mime   string
	Kind   string
	Size   int64
	Width  int
	Height int
}

var allowed = map[string]string{
	"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif",
	"audio/mpeg": ".mp3", "audio/mp4": ".m4a", "audio/wave": ".wav", "audio/ogg": ".ogg", "application/ogg": ".ogg", "video/mp4": ".mp4", "application/pdf": ".pdf",
}

func (s *Store) Put(ctx context.Context, r io.Reader, maxBytes int64, filename string) (*Info, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("ফাইল খুব বড়")
	}
	mime := http.DetectContentType(data)
	if i := strings.Index(mime, ";"); i > 0 {
		mime = mime[:i]
	}
	if mime == "application/octet-stream" && strings.HasSuffix(strings.ToLower(filename), ".mp3") {
		mime = "audio/mpeg"
	}
	ext, ok := allowed[mime]
	if !ok {
		return nil, fmt.Errorf("এই ধরনের ফাইল অনুমোদিত নয় (%s)", mime)
	}
	info := &Info{Mime: mime, Size: int64(len(data)), Kind: strings.Split(mime, "/")[0]}
	if mime == "application/ogg" {
		info.Kind = "audio"
	}
	if info.Kind == "application" {
		info.Kind = "file"
	}
	if info.Kind == "image" {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("ছবিটি পড়া যাচ্ছে না")
		}
		info.Width, info.Height = cfg.Width, cfg.Height
	}
	now := time.Now()
	info.Key = path.Join(now.Format("2006/01"), secure.RandomToken(12)+ext)
	_, err = s.Client.PutObject(ctx, s.Bucket, info.Key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: mime, CacheControl: "public, max-age=31536000, immutable",
	})
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	return s.Client.RemoveObject(ctx, s.Bucket, key, minio.RemoveObjectOptions{})
}
