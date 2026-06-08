package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"manajemen_message/repository"

	"github.com/gofiber/fiber/v2"
)

type StoredFile struct {
	Path      string `json:"path"`
	PublicURL string `json:"public_url"`
	Filename  string `json:"filename"`
	Size      int64  `json:"size"`
}

type StorageService struct {
	settings repository.RuntimeSettings
}

func NewStorageService(settings repository.RuntimeSettings) *StorageService {
	return &StorageService{settings: settings}
}

func randomHex(n int) string {
	if n <= 0 {
		n = 8
	}
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func normalizeExts(exts []string) map[string]bool {
	allowed := map[string]bool{}
	for _, ext := range exts {
		ext = strings.ToLower(strings.TrimSpace(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		allowed[ext] = true
	}
	return allowed
}

func (s *StorageService) SaveFiberFile(c *fiber.Ctx, fieldName string, subDir string) (*StoredFile, error) {
	file, err := c.FormFile(fieldName)
	if err != nil {
		return nil, err
	}
	return s.SaveMultipartFile(c, file, subDir)
}

func (s *StorageService) SaveMultipartFile(c *fiber.Ctx, file *multipart.FileHeader, subDir string) (*StoredFile, error) {
	if file == nil {
		return nil, fmt.Errorf("file tidak ditemukan")
	}

	maxBytes := int64(s.settings.StorageMaxFileSizeMB)
	if maxBytes <= 0 {
		maxBytes = 5
	}
	maxBytes *= 1024 * 1024
	if file.Size > maxBytes {
		return nil, fmt.Errorf("ukuran file melebihi batas %d MB", s.settings.StorageMaxFileSizeMB)
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := normalizeExts(s.settings.StorageAllowedExtensions)
	if len(allowed) > 0 && !allowed[ext] {
		return nil, fmt.Errorf("ekstensi %s tidak diizinkan", ext)
	}

	provider := strings.ToLower(strings.TrimSpace(s.settings.StorageProvider))
	if provider == "" {
		provider = "local"
	}
	if provider != "local" && provider != "path" && provider != "drive" {
		return nil, fmt.Errorf("provider storage %s tidak didukung", provider)
	}
	basePath := strings.TrimSpace(s.settings.StorageBasePath)
	if basePath == "" {
		basePath = "./storage"
	}

	// Provider local/path/drive semuanya diterapkan sebagai filesystem target.
	// Untuk drive, base_path diarahkan ke folder Google Drive yang sudah dimount/sync di server.
	targetDir := filepath.Join(basePath, subDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("gagal membuat folder storage: %w", err)
	}

	name := fmt.Sprintf("%s_%s%s", time.Now().Format("20060102150405"), randomHex(6), ext)
	fullPath := filepath.Join(targetDir, name)
	if err := c.SaveFile(file, fullPath); err != nil {
		return nil, fmt.Errorf("gagal menyimpan file: %w", err)
	}

	publicBase := strings.TrimRight(strings.TrimSpace(s.settings.StoragePublicBaseURL), "/")
	publicURL := ""
	if publicBase != "" {
		publicURL = publicBase + "/" + strings.Trim(strings.ReplaceAll(filepath.ToSlash(filepath.Join(subDir, name)), "//", "/"), "/")
	}

	return &StoredFile{Path: fullPath, PublicURL: publicURL, Filename: name, Size: file.Size}, nil
}
