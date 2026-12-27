package main

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func storageClient(r *http.Request) (*s3.Client, string, error) {
	bucket := os.Getenv("S3_BUCKET")
	cfg, e := config.LoadDefaultConfig(r.Context(), config.WithRegion(os.Getenv("AWS_REGION")))
	if e != nil {
		return nil, bucket, e
	}
	c := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint := os.Getenv("S3_ENDPOINT"); endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	})
	return c, bucket, nil
}
func storageRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/pitch-photo", func(w http.ResponseWriter, r *http.Request) {
		pitch := r.URL.Query().Get("pitch")
		if r.Method == "POST" {
			id := uid(r)
			role := roleOf(id)
			if role != "organizer" && role != "admin" {
				fail(w, 403, "Organizer required")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
			data, e := io.ReadAll(r.Body)
			if e != nil {
				fail(w, 400, "Image too large")
				return
			}
			cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
			if e != nil || (format != "jpeg" && format != "png") || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 24000000 {
				fail(w, 400, "Invalid image")
				return
			}
			if _, _, e = image.Decode(bytes.NewReader(data)); e != nil {
				fail(w, 400, "Invalid image data")
				return
			}
			var exists string
			if db.QueryRow(`SELECT p.id::text FROM pitches p JOIN organizations o ON o.id=p.organization_id
			 WHERE p.id::text=$1 AND can_manage_owner($2,o.owner::text)`, pitch, id).Scan(&exists) != nil {
				fail(w, 404, "Pitch unavailable")
				return
			}
			c, b, e := storageClient(r)
			if e != nil || b == "" {
				fail(w, 503, "Storage not configured")
				return
			}
			key := "pitches/" + exists + "/" + token()
			_, e = c.PutObject(r.Context(), &s3.PutObjectInput{Bucket: aws.String(b), Key: aws.String(key), Body: bytes.NewReader(data), ContentType: aws.String("image/" + format)})
			if e != nil {
				fail(w, 502, "Storage unavailable")
				return
			}
			if _, e = db.Exec("UPDATE pitches SET photo_key=$1 WHERE id::text=$2", key, exists); e != nil {
				fail(w, 500, "Photo could not be saved")
				return
			}
			send(w, true)
			return
		}
		if r.Method != "GET" {
			fail(w, 405, "Method not allowed")
			return
		}
		var key string
		if db.QueryRow("SELECT photo_key FROM pitches WHERE id::text=$1 AND photo_key IS NOT NULL", pitch).Scan(&key) != nil {
			fail(w, 404, "Photo unavailable")
			return
		}
		c, b, e := storageClient(r)
		if e != nil || b == "" {
			fail(w, 503, "Storage not configured")
			return
		}
		obj, e := c.GetObject(r.Context(), &s3.GetObjectInput{Bucket: aws.String(b), Key: aws.String(key)})
		if e != nil {
			fail(w, 502, "Storage unavailable")
			return
		}
		defer obj.Body.Close()
		if obj.ContentType != nil {
			w.Header().Set("Content-Type", *obj.ContentType)
		}
		io.Copy(w, obj.Body)
	})
}
