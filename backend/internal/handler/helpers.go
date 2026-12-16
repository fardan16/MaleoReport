package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"maleoreport/internal/model"
)

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return model.WrapError(model.ErrBadRequest, "format JSON tidak valid")
	}
	return nil
}

func parseID(r *http.Request, param string) (int64, error) {
	raw := chi.URLParam(r, param)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, model.WrapError(model.ErrBadRequest, "parameter ID tidak valid")
	}
	return id, nil
}

func isMultipart(r *http.Request) bool {
	return strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data")
}

func saveUploadedPhotos(w http.ResponseWriter, r *http.Request, uploadDir, prefix string, maxCount int) ([]string, error) {
	const maxTotalBytes = 16 << 20
	const maxPerFileBytes = 5 << 20

	r.Body = http.MaxBytesReader(w, r.Body, maxTotalBytes)
	if err := r.ParseMultipartForm(maxTotalBytes); err != nil {
		return nil, model.WrapError(model.ErrBadRequest, "ukuran upload melebihi batas (maks 5MB per foto)")
	}

	var headers []*multipart.FileHeader
	if r.MultipartForm != nil {
		headers = append(headers, r.MultipartForm.File["photos"]...)
		headers = append(headers, r.MultipartForm.File["photo"]...)
	}

	if len(headers) == 0 {
		return []string{}, nil
	}
	if len(headers) > maxCount {
		return nil, model.WrapErrorf(model.ErrBadRequest, "maksimal %d foto yang dapat diunggah", maxCount)
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, err
	}

	var savedPaths []string
	var diskPaths []string
	cleanup := func() {
		for _, p := range diskPaths {
			_ = os.Remove(p)
		}
	}

	now := time.Now().UnixNano()
	for i, fh := range headers {
		if fh.Size > maxPerFileBytes {
			cleanup()
			return nil, model.WrapError(model.ErrBadRequest, "ukuran tiap foto maksimal 5MB")
		}

		ext := strings.ToLower(filepath.Ext(fh.Filename))
		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			cleanup()
			return nil, model.WrapError(model.ErrBadRequest, "format foto harus jpg, jpeg, png, atau webp")
		}

		src, err := fh.Open()
		if err != nil {
			cleanup()
			return nil, err
		}

		buf := make([]byte, 512)
		n, err := src.Read(buf)
		if err != nil && err != io.EOF {
			src.Close()
			cleanup()
			return nil, err
		}
		if !strings.HasPrefix(http.DetectContentType(buf[:n]), "image/") {
			src.Close()
			cleanup()
			return nil, model.WrapError(model.ErrBadRequest, "file yang diunggah bukan gambar valid")
		}
		if _, err := src.Seek(0, io.SeekStart); err != nil {
			src.Close()
			cleanup()
			return nil, err
		}

		filename := fmt.Sprintf("%s-%d-%d%s", prefix, now, i+1, ext)
		dstPath := filepath.Join(uploadDir, filename)
		dst, err := os.Create(dstPath)
		if err != nil {
			src.Close()
			cleanup()
			return nil, err
		}
		if _, err := io.Copy(dst, src); err != nil {
			src.Close()
			dst.Close()
			_ = os.Remove(dstPath)
			cleanup()
			return nil, err
		}
		src.Close()
		if err := dst.Close(); err != nil {
			_ = os.Remove(dstPath)
			cleanup()
			return nil, err
		}

		diskPaths = append(diskPaths, dstPath)
		savedPaths = append(savedPaths, "/uploads/"+filename)
	}

	return savedPaths, nil
}

func cleanupPublicPhotos(uploadDir string, publicPaths []string) {
	for _, p := range publicPaths {
		base := filepath.Base(p)
		if !strings.HasPrefix(base, "seed-") {
			_ = os.Remove(filepath.Join(uploadDir, base))
		}
	}
}
